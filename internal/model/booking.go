package model

import "time"

type Booking struct {
	ID               string    `json:"id"`
	SlotID           string    `json:"slotId"`
	UserID           string    `json:"userId"`
	Status           string    `json:"status"`
	ConferenceLink   *string   `json:"conferenceLink,omitempty"`
	CreatedAt        time.Time `json:"createdAt,omitempty"`
}

type CreateBookingRequest struct {
	SlotID             string `json:"slotId"`
	CreateConferenceLink bool   `json:"createConferenceLink,omitempty"`
}

type ListBookingsResponse struct {
	Bookings   []Booking  `json:"bookings"`
	Pagination Pagination `json:"pagination"`
}

type Pagination struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
	Total    int `json:"total"`
}