package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"room-booking-service/internal/middleware"
	"room-booking-service/internal/service"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	authService     *service.AuthService
	roomService     *service.RoomService
	scheduleService *service.ScheduleService
	slotService     *service.SlotService
	bookingService  *service.BookingService
}

func NewHandler(
	auth *service.AuthService,
	room *service.RoomService,
	schedule *service.ScheduleService,
	slot *service.SlotService,
	booking *service.BookingService,
) *Handler {
	return &Handler{
		authService:     auth,
		roomService:     room,
		scheduleService: schedule,
		slotService:     slot,
		bookingService:  booking,
	}
}

func (h *Handler) SetupRoutes(r chi.Router, authMW *middleware.AuthMiddleware) {
	// === Public endpoints (без авторизации) ===
	// /_info — обязательный эндпоинт
	r.Get("/_info", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// /dummyLogin — тестовый вход
	r.Post("/dummyLogin", h.dummyLogin)

	// === Protected: Rooms (требуют авторизации) ===
	r.With(authMW.RequireAuth).Route("/rooms", func(r chi.Router) {
		r.Get("/list", h.listRooms)
		r.With(authMW.RequireRole("admin")).Post("/create", h.createRoom)

		r.Route("/{roomId}", func(r chi.Router) {
			r.With(authMW.RequireRole("admin")).Post("/schedule/create", h.createSchedule)
			r.Get("/slots/list", h.listAvailableSlots)
		})
	})

	// === Protected: Bookings ===
	r.With(authMW.RequireAuth).Route("/bookings", func(r chi.Router) {
		r.With(authMW.RequireRole("user")).Post("/create", h.createBooking)
		r.With(authMW.RequireRole("admin")).Get("/list", h.listBookings)
		r.With(authMW.RequireRole("user")).Get("/my", h.listUserBookings)

		r.With(authMW.RequireRole("user")).Route("/{bookingId}", func(r chi.Router) {
			r.Post("/cancel", h.cancelBooking)
		})
	})
}

// === Helpers ===

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"error": map[string]string{"code": code, "message": message},
	})
}

func getQueryInt(r *http.Request, key string, defaultVal int) int {
	val := r.URL.Query().Get(key)
	if val == "" {
		return defaultVal
	}
	i, _ := strconv.Atoi(val)
	return i
}