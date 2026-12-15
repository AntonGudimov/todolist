package http

import (
	"log/slog"

	"github.com/AntonGudimov/todolist/pkg/httpserver/health"
	"github.com/AntonGudimov/todolist/pkg/httpserver/middleware"

	"github.com/gin-gonic/gin"
)

func NewRouter(
	logger *slog.Logger,
	healthHandler *health.HealthHandler,
) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())

	router.GET("/health", healthHandler.Health)

	api := router.Group("/api")
	api.Use(middleware.RequestIDMiddleware())
	api.Use(middleware.SlogMiddleware(logger))

	// Versioned business routes (/api/v1/lists) are registered here once usecases are implemented.
	_ = api.Group("/v1")
	return router
}
