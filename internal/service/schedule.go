package service

import (
	"context"
	"fmt"
	"time"

	"room-booking-service/internal/model"
	"room-booking-service/internal/repository"

	"github.com/google/uuid"
)

type ScheduleService struct {
	repo     repository.ScheduleRepository
	roomRepo repository.RoomRepository
	slotRepo repository.SlotRepository
}

func NewScheduleService(
	repo repository.ScheduleRepository,
	roomRepo repository.RoomRepository,
	slotRepo repository.SlotRepository,
) *ScheduleService {
	return &ScheduleService{
		repo:     repo,
		roomRepo: roomRepo,
		slotRepo: slotRepo,
	}
}

func (s *ScheduleService) CreateSchedule(ctx context.Context, roomID string, req *model.Schedule) (*model.Schedule, error) {
	if err := req.Validate(); err != nil {
		return nil, model.ErrInvalidInput
	}

	_, err := s.roomRepo.GetRoomByID(ctx, roomID)
	if err != nil {
		if err == model.ErrRoomNotFound {
			return nil, model.ErrRoomNotFound
		}
		return nil, fmt.Errorf("failed to check room: %w", err)
	}

	_, err = s.repo.GetScheduleByRoomID(ctx, roomID)
	if err == nil {
		return nil, model.ErrScheduleExists
	}
	// 🔥 ИСПРАВЛЕНИЕ 2: добавили err != nil
	if err != nil && err != model.ErrNotFound {
		return nil, fmt.Errorf("failed to check schedule: %w", err)
	}

	schedule := &model.Schedule{
		ID:         uuid.New().String(),
		RoomID:     roomID,
		DaysOfWeek: req.DaysOfWeek,
		StartTime:  req.StartTime,
		EndTime:    req.EndTime,
	}

	if err := s.repo.CreateSchedule(ctx, schedule); err != nil {
		if err == model.ErrScheduleExists {
			return nil, model.ErrScheduleExists
		}
		return nil, fmt.Errorf("failed to create schedule: %w", err)
	}

	// Генерация слотов на 7 дней вперёд
	dateFrom := time.Now().UTC().Format("2006-01-02")
	dateTo := time.Now().UTC().AddDate(0, 0, 7).Format("2006-01-02")

	if err := s.slotRepo.GenerateSlotsForRoom(ctx, roomID, schedule, dateFrom, dateTo); err != nil {
		return nil, fmt.Errorf("failed to generate slots: %w", err)
	}

	return schedule, nil
}

func (s *ScheduleService) GetScheduleByRoomID(ctx context.Context, roomID string) (*model.Schedule, error) {
	return s.repo.GetScheduleByRoomID(ctx, roomID)
}