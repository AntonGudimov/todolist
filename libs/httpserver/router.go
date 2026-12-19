package httpserver

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

type RouteRegistrar func(*gin.Engine)

func NewRouter(logger *slog.Logger, registerRoutes RouteRegistrar) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(RequestIDMiddleware())
	router.Use(SlogMiddleware(logger))

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	if registerRoutes != nil {
		registerRoutes(router)
	}
	return router
}
