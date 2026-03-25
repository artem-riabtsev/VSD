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

type bookingRepository struct {
	pool *pgxpool.Pool
}

func NewBookingRepository(pool *pgxpool.Pool) BookingRepository {
	return &bookingRepository{pool: pool}
}

func (r *bookingRepository) CreateBooking(ctx context.Context, booking *model.Booking) error {
	if booking.ID == "" {
		booking.ID = uuid.New().String()
	}

	query := `
		INSERT INTO bookings (id, slot_id, user_id, status, conference_link, created_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
	`
	_, err := r.pool.Exec(ctx, query,
		booking.ID, booking.SlotID, booking.UserID, booking.Status, booking.ConferenceLink,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return model.ErrSlotAlreadyBooked
		}
		return fmt.Errorf("failed to create booking: %w", err)
	}
	return nil
}

func (r *bookingRepository) GetBookingByID(ctx context.Context, id string) (*model.Booking, error) {
	query := `
		SELECT id, slot_id, user_id, status, conference_link, created_at
		FROM bookings
		WHERE id = $1
	`
	var booking model.Booking
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&booking.ID, &booking.SlotID, &booking.UserID, &booking.Status, &booking.ConferenceLink, &booking.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, model.ErrBookingNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get booking: %w", err)
	}
	return &booking, nil
}

func (r *bookingRepository) GetBookingBySlotID(ctx context.Context, slotID string) (*model.Booking, error) {
	query := `
		SELECT id, slot_id, user_id, status, conference_link, created_at
		FROM bookings
		WHERE slot_id = $1 AND status = 'active'
	`
	var booking model.Booking
	err := r.pool.QueryRow(ctx, query, slotID).Scan(
		&booking.ID, &booking.SlotID, &booking.UserID, &booking.Status, &booking.ConferenceLink, &booking.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, model.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get booking by slot: %w", err)
	}
	return &booking, nil
}

func (r *bookingRepository) CancelBooking(ctx context.Context, id string) error {
	query := `
		UPDATE bookings
		SET status = 'cancelled'
		WHERE id = $1 AND status = 'active'
	`
	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to cancel booking: %w", err)
	}
	if result.RowsAffected() == 0 {
		var exists bool
		err := r.pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM bookings WHERE id = $1)", id).Scan(&exists)
		if err == nil && !exists {
			return model.ErrBookingNotFound
		}
		return nil
	}
	return nil
}

func (r *bookingRepository) ListBookings(ctx context.Context, page, pageSize int) ([]*model.Booking, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	offset := (page - 1) * pageSize

	var total int
	err := r.pool.QueryRow(ctx, "SELECT COUNT(*) FROM bookings").Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count bookings: %w", err)
	}

	query := `
		SELECT id, slot_id, user_id, status, conference_link, created_at
		FROM bookings
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.pool.Query(ctx, query, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list bookings: %w", err)
	}
	defer rows.Close()

	bookings := []*model.Booking{}
	for rows.Next() {
		var booking model.Booking
		if err := rows.Scan(&booking.ID, &booking.SlotID, &booking.UserID, &booking.Status, &booking.ConferenceLink, &booking.CreatedAt); err != nil {
			return nil, 0, fmt.Errorf("failed to scan booking: %w", err)
		}
		bookings = append(bookings, &booking)
	}
	return bookings, total, nil
}

func (r *bookingRepository) ListUserBookings(ctx context.Context, userID string, fromTime string) ([]*model.Booking, error) {
	var from time.Time
	var err error
	if fromTime != "" {
		from, err = time.Parse(time.RFC3339, fromTime)
		if err != nil {
			return nil, fmt.Errorf("invalid fromTime: %w", err)
		}
	} else {
		from = time.Now().UTC()
	}

	query := `
		SELECT b.id, b.slot_id, b.user_id, b.status, b.conference_link, b.created_at
		FROM bookings b
		JOIN slots s ON b.slot_id = s.id
		WHERE b.user_id = $1 
		  AND b.status = 'active'
		  AND s.start_time >= $2
		ORDER BY s.start_time
	`
	rows, err := r.pool.Query(ctx, query, userID, from)
	if err != nil {
		return nil, fmt.Errorf("failed to list user bookings: %w", err)
	}
	defer rows.Close()

	bookings := []*model.Booking{}
	for rows.Next() {
		var booking model.Booking
		if err := rows.Scan(&booking.ID, &booking.SlotID, &booking.UserID, &booking.Status, &booking.ConferenceLink, &booking.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan booking: %w", err)
		}
		bookings = append(bookings, &booking)
	}
	return bookings, nil
}