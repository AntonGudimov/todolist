package auth

import (
	"github.com/AntonGudimov/todolist/services/iam/internal/usecase"
	"log/slog"
)

type AuthHandler struct {
	authService usecase.AuthService
	logger      *slog.Logger
}

func NewAuthHandler(authService usecase.AuthService, logger *slog.Logger) *AuthHandler {
	return &AuthHandler{authService: authService, logger: logger}
}
