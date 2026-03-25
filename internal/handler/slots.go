package handler

import (
	"net/http"

	"room-booking-service/internal/model"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) listAvailableSlots(w http.ResponseWriter, r *http.Request) {
	roomID := chi.URLParam(r, "roomId")
	if roomID == "" {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "roomId is required")
		return
	}

	date := r.URL.Query().Get("date")
	if date == "" {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "date parameter is required")
		return
	}

	slots, err := h.slotService.ListAvailableSlots(r.Context(), roomID, date)
	if err != nil {
		switch err {
		case model.ErrRoomNotFound:
			writeError(w, http.StatusNotFound, "ROOM_NOT_FOUND", "room not found")
		default:
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		}
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{"slots": slots})
}