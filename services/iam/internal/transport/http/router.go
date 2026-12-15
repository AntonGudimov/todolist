package http

import (
	"log/slog"

	"github.com/AntonGudimov/todolist/pkg/httpserver/health"
	"github.com/AntonGudimov/todolist/pkg/httpserver/middleware"
	"github.com/AntonGudimov/todolist/services/iam/internal/transport/http/jwks"
	v1 "github.com/AntonGudimov/todolist/services/iam/internal/transport/http/v1"
	v1Auth "github.com/AntonGudimov/todolist/services/iam/internal/transport/http/v1/auth"

	"github.com/gin-gonic/gin"
)

func NewRouter(
	logger *slog.Logger,
	authHandlerV1 *v1Auth.AuthHandler,
	healthHandler *health.HealthHandler,
	jwksHandler *jwks.JWKSHandler,
) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())

	router.GET("/health", healthHandler.Health)
	router.GET(
		"/.well-known/jwks.json",
		middleware.RequestIDMiddleware(),
		middleware.SlogMiddleware(logger),
		jwksHandler.JWKS,
	)

	api := router.Group("/api")
	api.Use(middleware.RequestIDMiddleware())
	api.Use(middleware.SlogMiddleware(logger))

	v1RouterGroup := api.Group("/v1")
	v1.RegisterRouters(v1RouterGroup, authHandlerV1)
	return router
}
