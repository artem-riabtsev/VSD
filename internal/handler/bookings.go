package handler

import (
	"encoding/json"
	"net/http"

	"room-booking-service/internal/middleware"
	"room-booking-service/internal/model"

	"github.com/go-chi/chi/v5"
)

type createBookingReq struct {
	SlotID               string `json:"slotId"`
	CreateConferenceLink bool   `json:"createConferenceLink,omitempty"`
}

func (h *Handler) createBooking(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.ContextKeyUserID).(string)

	var req createBookingReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	booking, err := h.bookingService.CreateBooking(r.Context(), req.SlotID, userID, req.CreateConferenceLink)
	if err != nil {
		switch err {
		case model.ErrInvalidInput:
			writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "slot is in the past")
		case model.ErrSlotNotFound:
			writeError(w, http.StatusNotFound, "SLOT_NOT_FOUND", "slot not found")
		case model.ErrSlotAlreadyBooked:
			writeError(w, http.StatusConflict, "SLOT_ALREADY_BOOKED", "slot is already booked")
		default:
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		}
		return
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{"booking": booking})
}

func (h *Handler) listBookings(w http.ResponseWriter, r *http.Request) {
	page := getQueryInt(r, "page", 1)
	pageSize := getQueryInt(r, "pageSize", 20)

	bookings, total, err := h.bookingService.ListBookings(r.Context(), page, pageSize)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"bookings": bookings,
		"pagination": map[string]int{
			"page":     page,
			"pageSize": pageSize,
			"total":    total,
		},
	})
}

func (h *Handler) listUserBookings(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.ContextKeyUserID).(string)

	bookings, err := h.bookingService.ListUserBookings(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{"bookings": bookings})
}

func (h *Handler) cancelBooking(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.ContextKeyUserID).(string)
	bookingID := chi.URLParam(r, "bookingId")

	booking, err := h.bookingService.CancelBooking(r.Context(), bookingID, userID)
	if err != nil {
		switch err {
		case model.ErrBookingNotFound:
			writeError(w, http.StatusNotFound, "BOOKING_NOT_FOUND", "booking not found")
		case model.ErrForbidden:
			writeError(w, http.StatusForbidden, "FORBIDDEN", "cannot cancel another user's booking")
		default:
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		}
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{"booking": booking})
}