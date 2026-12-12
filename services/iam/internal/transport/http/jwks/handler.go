package jwks

import (
	"log/slog"
	"todolist/internal/usecase"
)

type JWKSHandler struct {
	jwksService usecase.JWKSService
	logger      *slog.Logger
}

func NewJWKSHandler(jwksService usecase.JWKSService, logger *slog.Logger) *JWKSHandler {
	return &JWKSHandler{jwksService: jwksService, logger: logger}
}
