package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"room-booking-service/internal/model"
	"room-booking-service/internal/repository"
)

type SlotService struct {
	slotRepo     repository.SlotRepository
	scheduleRepo repository.ScheduleRepository
	roomRepo     repository.RoomRepository
}

func NewSlotService(
	slotRepo repository.SlotRepository,
	scheduleRepo repository.ScheduleRepository,
	roomRepo repository.RoomRepository,
) *SlotService {
	return &SlotService{
		slotRepo:     slotRepo,
		scheduleRepo: scheduleRepo,
		roomRepo:     roomRepo,
	}
}

func (s *SlotService) GenerateSlots(ctx context.Context, roomID string, dateFrom, dateTo string) error {
	_, err := s.roomRepo.GetRoomByID(ctx, roomID)
	if err != nil {
		if err == model.ErrRoomNotFound {
			return model.ErrRoomNotFound
		}
		return fmt.Errorf("failed to check room: %w", err)
	}

	schedule, err := s.scheduleRepo.GetScheduleByRoomID(ctx, roomID)
	if err != nil {
		if err == model.ErrNotFound {
			return nil
		}
		return fmt.Errorf("failed to get schedule: %w", err)
	}

	if err := s.slotRepo.GenerateSlotsForRoom(ctx, roomID, schedule, dateFrom, dateTo); err != nil {
		return fmt.Errorf("failed to generate slots: %w", err)
	}

	return nil
}

func (s *SlotService) ListAvailableSlots(ctx context.Context, roomID, date string) ([]*model.Slot, error) {
	_, err := s.roomRepo.GetRoomByID(ctx, roomID)
	if err != nil {
		if err == model.ErrRoomNotFound {
			return nil, model.ErrRoomNotFound
		}
		return nil, fmt.Errorf("failed to check room: %w", err)
	}

	_, err = s.scheduleRepo.GetScheduleByRoomID(ctx, roomID)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return []*model.Slot{}, nil
		}
		return nil, fmt.Errorf("failed to get schedule: %w", err)
	}

	slots, err := s.slotRepo.ListAvailableSlots(ctx, roomID, date)
	if err != nil {
		return nil, fmt.Errorf("failed to list slots: %w", err)
	}

	return slots, nil
}

func (s *SlotService) GetSlotByID(ctx context.Context, id string) (*model.Slot, error) {
	slot, err := s.slotRepo.GetSlotByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return slot, nil
}

func (s *SlotService) IsSlotInPast(ctx context.Context, slotID string) (bool, error) {
	slot, err := s.slotRepo.GetSlotByID(ctx, slotID)
	if err != nil {
		return false, err
	}
	return slot.Start.Before(time.Now().UTC()), nil
}