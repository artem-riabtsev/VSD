package service

import (
	"context"
	"room-booking-service/internal/model"
	"room-booking-service/pkg/jwt"
)

type AuthService struct {
	jwt *jwt.JWT
}

func NewAuthService(j *jwt.JWT) *AuthService {
	return &AuthService{jwt: j}
}

func (s *AuthService) DummyLogin(ctx context.Context, role string) (string, error) {
	if role != "admin" && role != "user" {
		return "", model.ErrInvalidInput
	}
	return s.jwt.GenerateToken(role)
}