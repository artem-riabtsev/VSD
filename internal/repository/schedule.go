package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"room-booking-service/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type scheduleRepository struct {
	pool *pgxpool.Pool
}

func NewScheduleRepository(pool *pgxpool.Pool) ScheduleRepository {
	return &scheduleRepository{pool: pool}
}

func (r *scheduleRepository) CreateSchedule(ctx context.Context, schedule *model.Schedule) error {
	if schedule.ID == "" {
		schedule.ID = uuid.New().String()
	}

	query := `
		INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time, created_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
	`
	_, err := r.pool.Exec(ctx, query,
		schedule.ID, schedule.RoomID, schedule.DaysOfWeek, schedule.StartTime, schedule.EndTime,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return model.ErrScheduleExists
		}
		return fmt.Errorf("failed to create schedule: %w", err)
	}
	return nil
}

func (r *scheduleRepository) GetScheduleByRoomID(ctx context.Context, roomID string) (*model.Schedule, error) {
	query := `
		SELECT id, room_id, days_of_week, start_time, end_time
		FROM schedules
		WHERE room_id = $1
	`
	var schedule model.Schedule
	err := r.pool.QueryRow(ctx, query, roomID).Scan(
		&schedule.ID, &schedule.RoomID, &schedule.DaysOfWeek, &schedule.StartTime, &schedule.EndTime,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, model.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get schedule: %w", err)
	}
	return &schedule, nil
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	// PostgreSQL unique violation: SQLSTATE 23505
	return strings.Contains(errStr, "23505") ||
		strings.Contains(errStr, "duplicate key value violates unique constraint") ||
		strings.Contains(errStr, "schedules_room_id_key") ||
		strings.Contains(errStr, "pq: duplicate")
}