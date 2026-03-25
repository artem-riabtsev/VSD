package handler

import (
	"encoding/json"
	"net/http"

	"room-booking-service/internal/model"

	"github.com/go-chi/chi/v5"
)

func (h *Handler) createRoom(w http.ResponseWriter, r *http.Request) {
	var req model.CreateRoomRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	room, err := h.roomService.CreateRoom(r.Context(), &req)
	if err != nil {
		if err == model.ErrInvalidInput {
			writeError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		return
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{"room": room})
}

func (h *Handler) listRooms(w http.ResponseWriter, r *http.Request) {
	rooms, err := h.roomService.ListRooms(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"rooms": rooms})
}

func (h *Handler) createSchedule(w http.ResponseWriter, r *http.Request) {
	roomID := chi.URLParam(r, "roomId")
	if roomID == "" {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "roomId is required")
		return
	}

	var req model.Schedule
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	schedule, err := h.scheduleService.CreateSchedule(r.Context(), roomID, &req)
	if err != nil {
		switch err {
		case model.ErrInvalidInput:
			writeError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		case model.ErrRoomNotFound:
			writeError(w, http.StatusNotFound, "ROOM_NOT_FOUND", "room not found")
		case model.ErrScheduleExists:
			writeError(w, http.StatusConflict, "SCHEDULE_EXISTS", "schedule for this room already exists and cannot be changed")
		default:
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		}
		return
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{"schedule": schedule})
}