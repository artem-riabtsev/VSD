package service

import (
	"context"
	"fmt"
	"time"

	"room-booking-service/internal/model"
	"room-booking-service/internal/repository"

	"github.com/google/uuid"
)

type BookingService struct {
	bookingRepo repository.BookingRepository
	slotRepo    repository.SlotRepository
}

func NewBookingService(
	bookingRepo repository.BookingRepository,
	slotRepo repository.SlotRepository,
) *BookingService {
	return &BookingService{
		bookingRepo: bookingRepo,
		slotRepo:    slotRepo,
	}
}

func (s *BookingService) CreateBooking(
	ctx context.Context,
	slotID string,
	userID string,
	createConferenceLink bool,
) (*model.Booking, error) {
	slot, err := s.slotRepo.GetSlotByID(ctx, slotID)
	if err != nil {
		if err == model.ErrSlotNotFound {
			return nil, model.ErrSlotNotFound
		}
		return nil, fmt.Errorf("failed to get slot: %w", err)
	}

	if slot.Start.Before(time.Now().UTC()) {
		return nil, model.ErrInvalidInput
	}

	_, err = s.bookingRepo.GetBookingBySlotID(ctx, slotID)
	if err == nil {
		return nil, model.ErrSlotAlreadyBooked
	}
	if err != model.ErrNotFound {
		return nil, fmt.Errorf("failed to check booking: %w", err)
	}

	var conferenceLink *string
	if createConferenceLink {
		link := "https://meet.example.com/" + uuid.New().String()
		conferenceLink = &link
	}

	booking := &model.Booking{
		ID:             uuid.New().String(),
		SlotID:         slotID,
		UserID:         userID,
		Status:         "active",
		ConferenceLink: conferenceLink,
	}

	if err := s.bookingRepo.CreateBooking(ctx, booking); err != nil {
		if err == model.ErrSlotAlreadyBooked {
			return nil, model.ErrSlotAlreadyBooked
		}
		return nil, fmt.Errorf("failed to create booking: %w", err)
	}

	return booking, nil
}

func (s *BookingService) GetBookingByID(ctx context.Context, id string) (*model.Booking, error) {
	return s.bookingRepo.GetBookingByID(ctx, id)
}

func (s *BookingService) CancelBooking(ctx context.Context, id, userID string) (*model.Booking, error) {
	booking, err := s.bookingRepo.GetBookingByID(ctx, id)
	if err != nil {
		if err == model.ErrBookingNotFound {
			return nil, model.ErrBookingNotFound
		}
		return nil, fmt.Errorf("failed to get booking: %w", err)
	}

	if booking.UserID != userID {
		return nil, model.ErrForbidden
	}

	if err := s.bookingRepo.CancelBooking(ctx, id); err != nil {
		return nil, fmt.Errorf("failed to cancel booking: %w", err)
	}

	booking.Status = "cancelled"
	return booking, nil
}

func (s *BookingService) ListBookings(ctx context.Context, page, pageSize int) ([]*model.Booking, int, error) {
	return s.bookingRepo.ListBookings(ctx, page, pageSize)
}

func (s *BookingService) ListUserBookings(ctx context.Context, userID string) ([]*model.Booking, error) {
	return s.bookingRepo.ListUserBookings(ctx, userID, time.Now().UTC().Format(time.RFC3339))
}