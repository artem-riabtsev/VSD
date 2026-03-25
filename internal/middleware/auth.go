package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"room-booking-service/internal/model"
	"room-booking-service/pkg/jwt"
)

type contextKey string

const (
	ContextKeyUserID contextKey = "user_id"
	ContextKeyRole   contextKey = "role"
)

type AuthMiddleware struct {
	jwt *jwt.JWT
}

func NewAuthMiddleware(j *jwt.JWT) *AuthMiddleware {
	return &AuthMiddleware{jwt: j}
}

func (m *AuthMiddleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			writeJSONError(w, http.StatusUnauthorized, model.ErrUnauthorized)
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			writeJSONError(w, http.StatusUnauthorized, model.ErrUnauthorized)
			return
		}

		claims, err := m.jwt.ParseToken(parts[1])
		if err != nil {
			writeJSONError(w, http.StatusUnauthorized, model.ErrUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), ContextKeyUserID, claims.UserID)
		ctx = context.WithValue(ctx, ContextKeyRole, claims.Role)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (m *AuthMiddleware) RequireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role, ok := r.Context().Value(ContextKeyRole).(string)
			if !ok {
				writeJSONError(w, http.StatusUnauthorized, model.ErrUnauthorized)
				return
			}

			for _, allowed := range roles {
				if role == allowed {
					next.ServeHTTP(w, r)
					return
				}
			}

			writeJSONError(w, http.StatusForbidden, model.ErrForbidden)
		})
	}
}

func writeJSONError(w http.ResponseWriter, status int, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	fmt.Fprintf(w, `{"error":{"code":"%s","message":"%s"}}`, 
		getErrorCode(err), err.Error())
}

func getErrorCode(err error) string {
	switch err {
	case model.ErrUnauthorized:
		return "UNAUTHORIZED"
	case model.ErrForbidden:
		return "FORBIDDEN"
	case model.ErrNotFound, model.ErrRoomNotFound, model.ErrSlotNotFound, model.ErrBookingNotFound:
		return "NOT_FOUND"
	case model.ErrInvalidInput:
		return "INVALID_REQUEST"
	case model.ErrSlotAlreadyBooked:
		return "SLOT_ALREADY_BOOKED"
	case model.ErrScheduleExists:
		return "SCHEDULE_EXISTS"
	default:
		return "INTERNAL_ERROR"
	}
}