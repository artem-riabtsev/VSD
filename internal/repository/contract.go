package repository

import (
	"context"
	"room-booking-service/internal/model"
)

type RoomRepository interface {
	CreateRoom(ctx context.Context, room *model.Room) error
	GetRoomByID(ctx context.Context, id string) (*model.Room, error)
	ListRooms(ctx context.Context) ([]*model.Room, error)
}

type ScheduleRepository interface {
	CreateSchedule(ctx context.Context, schedule *model.Schedule) error
	GetScheduleByRoomID(ctx context.Context, roomID string) (*model.Schedule, error)
}

type SlotRepository interface {
	GenerateSlotsForRoom(ctx context.Context, roomID string, schedule *model.Schedule, dateFrom, dateTo string) error
	ListAvailableSlots(ctx context.Context, roomID string, date string) ([]*model.Slot, error)
	GetSlotByID(ctx context.Context, id string) (*model.Slot, error)
}

type BookingRepository interface {
	CreateBooking(ctx context.Context, booking *model.Booking) error
	GetBookingByID(ctx context.Context, id string) (*model.Booking, error)
	GetBookingBySlotID(ctx context.Context, slotID string) (*model.Booking, error)
	CancelBooking(ctx context.Context, id string) error
	ListBookings(ctx context.Context, page, pageSize int) ([]*model.Booking, int, error)
	ListUserBookings(ctx context.Context, userID string, fromTime string) ([]*model.Booking, error)
}