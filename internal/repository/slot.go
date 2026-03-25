package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"room-booking-service/internal/model"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type slotRepository struct {
	pool *pgxpool.Pool
}

func NewSlotRepository(pool *pgxpool.Pool) SlotRepository {
	return &slotRepository{pool: pool}
}

// 🔥 ИСПРАВЛЕНИЕ 1: NamespaceOID вместо NameSpaceOID
func GenerateSlotID(roomID string, start time.Time) string {
	key := fmt.Sprintf("%s-%s", roomID, start.UTC().Format("2006-01-02T15:04"))
	return uuid.NewSHA1(uuid.NameSpaceOID, []byte(key)).String()
}

func (r *slotRepository) GenerateSlotsForRoom(ctx context.Context, roomID string, schedule *model.Schedule, dateFrom, dateTo string) error {
	from, err := time.Parse("2006-01-02", dateFrom)
	if err != nil {
		return fmt.Errorf("invalid dateFrom: %w", err)
	}
	to, err := time.Parse("2006-01-02", dateTo)
	if err != nil {
		return fmt.Errorf("invalid dateTo: %w", err)
	}

	startTime, err := time.Parse("15:04", schedule.StartTime)
	if err != nil {
		return fmt.Errorf("invalid start_time: %w", err)
	}
	endTime, err := time.Parse("15:04", schedule.EndTime)
	if err != nil {
		return fmt.Errorf("invalid end_time: %w", err)
	}

	slotDuration := 30 * time.Minute

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	for date := from; !date.After(to); date = date.AddDate(0, 0, 1) {
		dayOfWeek := int(date.Weekday())
		if dayOfWeek == 0 {
			dayOfWeek = 7
		}
		if !containsInt(schedule.DaysOfWeek, dayOfWeek) {
			continue
		}

		// 🔥 ИСПРАВЛЕНИЕ 3: корректный цикл генерации слотов
		for current := startTime; current.Before(endTime); current = current.Add(slotDuration) {
			slotEnd := current.Add(slotDuration)
			// Пропускаем слот, если он выходит за границы endTime
			if slotEnd.After(endTime) {
				continue
			}

			slotStartTS := time.Date(date.Year(), date.Month(), date.Day(), current.Hour(), current.Minute(), 0, 0, time.UTC)
			slotEndTS := time.Date(date.Year(), date.Month(), date.Day(), slotEnd.Hour(), slotEnd.Minute(), 0, 0, time.UTC)

			slotID := GenerateSlotID(roomID, slotStartTS)

			query := `
				INSERT INTO slots (id, room_id, start_time, end_time, created_at)
				VALUES ($1, $2, $3, $4, NOW())
				ON CONFLICT (id) DO NOTHING
			`
			_, err := tx.Exec(ctx, query, slotID, roomID, slotStartTS, slotEndTS)
			if err != nil {
				return fmt.Errorf("failed to insert slot: %w", err)
			}
		}
	}

	return tx.Commit(ctx)
}

func (r *slotRepository) ListAvailableSlots(ctx context.Context, roomID string, date string) ([]*model.Slot, error) {
	targetDate, err := time.Parse("2006-01-02", date)
	if err != nil {
		return nil, fmt.Errorf("invalid date: %w", err)
	}
	startOfDay := targetDate.Truncate(24 * time.Hour)
	endOfDay := startOfDay.Add(24 * time.Hour)

	query := `
		SELECT id, room_id, start_time, end_time
		FROM slots
		WHERE room_id = $1 
		  AND start_time >= $2 
		  AND start_time < $3
		ORDER BY start_time
	`
	rows, err := r.pool.Query(ctx, query, roomID, startOfDay, endOfDay)
	if err != nil {
		return nil, fmt.Errorf("failed to query slots: %w", err)
	}
	defer rows.Close()

	slots := []*model.Slot{}
	for rows.Next() {
		var slot model.Slot
		if err := rows.Scan(&slot.ID, &slot.RoomID, &slot.Start, &slot.End); err != nil {
			return nil, fmt.Errorf("failed to scan slot: %w", err)
		}
		slots = append(slots, &slot)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating slots: %w", err)
	}

	return slots, nil
}

func (r *slotRepository) GetSlotByID(ctx context.Context, id string) (*model.Slot, error) {
	query := `
		SELECT id, room_id, start_time, end_time
		FROM slots
		WHERE id = $1
	`
	var slot model.Slot
	err := r.pool.QueryRow(ctx, query, id).Scan(&slot.ID, &slot.RoomID, &slot.Start, &slot.End)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, model.ErrSlotNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get slot: %w", err)
	}
	return &slot, nil
}

func containsInt(slice []int, val int) bool {
	for _, v := range slice {
		if v == val {
			return true
		}
	}
	return false
}