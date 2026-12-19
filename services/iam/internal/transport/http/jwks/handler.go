package jwks

import (
	"github.com/AntonGudimov/todolist/services/iam/internal/usecase"
	"log/slog"
)

type JWKSHandler struct {
	jwksService usecase.JWKSService
	logger      *slog.Logger
}

func NewJWKSHandler(jwksService usecase.JWKSService, logger *slog.Logger) *JWKSHandler {
	return &JWKSHandler{jwksService: jwksService, logger: logger}
}
