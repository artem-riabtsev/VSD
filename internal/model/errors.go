package model

import "errors"

var (
	ErrInvalidInput    = errors.New("invalid request")
	ErrUnauthorized    = errors.New("unauthorized")
	ErrNotFound        = errors.New("not found")
	ErrRoomNotFound    = errors.New("room not found")
	ErrSlotNotFound    = errors.New("slot not found")
	ErrSlotAlreadyBooked = errors.New("slot is already booked")
	ErrBookingNotFound = errors.New("booking not found")
	ErrForbidden       = errors.New("forbidden")
	ErrScheduleExists  = errors.New("schedule for this room already exists and cannot be changed")
	ErrInternalError   = errors.New("internal server error")
)