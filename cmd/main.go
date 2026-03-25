package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"room-booking-service/internal/handler"
	"room-booking-service/internal/middleware"
	"room-booking-service/internal/repository"
	"room-booking-service/internal/service"
	"room-booking-service/pkg/config"
	"room-booking-service/pkg/database"
	"room-booking-service/pkg/jwt"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	dbPool, err := database.New(ctx, cfg.Database)
	if err != nil {
		slog.Warn("Database not available yet", "error", err)
	}
	defer func() {
		if dbPool != nil {
			dbPool.Close()
			slog.Info("Database connection closed")
		}
	}()

	jwtService := jwt.New(cfg.JWT.Secret, cfg.JWT.Expiry, cfg.JWT.AdminUUID, cfg.JWT.UserUUID)

	roomRepo := repository.NewRoomRepository(dbPool)
	scheduleRepo := repository.NewScheduleRepository(dbPool)
	slotRepo := repository.NewSlotRepository(dbPool)
	bookingRepo := repository.NewBookingRepository(dbPool)

	roomService := service.NewRoomService(roomRepo)
	scheduleService := service.NewScheduleService(scheduleRepo, roomRepo, slotRepo)
	slotService := service.NewSlotService(slotRepo, scheduleRepo, roomRepo)
	bookingService := service.NewBookingService(bookingRepo, slotRepo)
	authService := service.NewAuthService(jwtService)

	authMW := middleware.NewAuthMiddleware(jwtService)
	h := handler.NewHandler(authService, roomService, scheduleService, slotService, bookingService)

	// === ВАЖНО: Сначала создаём роутер, потом подключаем маршруты ===
	r := chi.NewRouter()
	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(chimiddleware.Recoverer)
	r.Use(chimiddleware.Logger)

	// Подключаем ВСЕ маршруты через handler
	h.SetupRoutes(r, authMW)

	// === Запуск сервера ===
	port := fmt.Sprintf(":%d", cfg.Server.Port)
	slog.Info("Starting server", "port", port)

	server := &http.Server{
		Addr:    port,
		Handler: r,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("Server failed", "error", err)
			cancel()
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("Shutting down server...")
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("Server forced to shutdown", "error", err)
	}

	slog.Info("Server stopped")
}