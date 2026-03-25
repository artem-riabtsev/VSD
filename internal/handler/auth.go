package handler

import (
	"encoding/json"
	"net/http"

	"room-booking-service/internal/model"
)

type dummyLoginReq struct {
	Role string `json:"role"`
}

func (h *Handler) dummyLogin(w http.ResponseWriter, r *http.Request) {
	var req dummyLoginReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request body")
		return
	}

	token, err := h.authService.DummyLogin(r.Context(), req.Role)
	if err != nil {
		if err == model.ErrInvalidInput {
			writeError(w, http.StatusBadRequest, "INVALID_REQUEST", "role must be 'admin' or 'user'")
			return
		}
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"token": token})
}

func (h *Handler) info(w http.ResponseWriter) {
	w.WriteHeader(http.StatusOK)
}