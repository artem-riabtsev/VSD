package service

import (
	"context"
	"fmt"

	"room-booking-service/internal/model"
	"room-booking-service/internal/repository"

	"github.com/google/uuid"
)

type RoomService struct {
	repo repository.RoomRepository
}

func NewRoomService(repo repository.RoomRepository) *RoomService {
	return &RoomService{repo: repo}
}

func (s *RoomService) CreateRoom(ctx context.Context, req *model.CreateRoomRequest) (*model.Room, error) {
	if req.Name == "" {
		return nil, model.ErrInvalidInput
	}
	if req.Capacity != nil && *req.Capacity <= 0 {
		return nil, model.ErrInvalidInput
	}

	room := &model.Room{
		ID:          uuid.New().String(),
		Name:        req.Name,
		Description: req.Description,
		Capacity:    req.Capacity,
	}

	if err := s.repo.CreateRoom(ctx, room); err != nil {
		return nil, fmt.Errorf("failed to create room: %w", err)
	}
	return room, nil
}

func (s *RoomService) GetRoomByID(ctx context.Context, id string) (*model.Room, error) {
	return s.repo.GetRoomByID(ctx, id)
}

func (s *RoomService) ListRooms(ctx context.Context) ([]*model.Room, error) {
	return s.repo.ListRooms(ctx)
}