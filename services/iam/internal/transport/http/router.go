package http

import (
	"github.com/AntonGudimov/todolist/libs/httpserver"
	"github.com/AntonGudimov/todolist/services/iam/internal/transport/http/jwks"
	v1 "github.com/AntonGudimov/todolist/services/iam/internal/transport/http/v1"
	v1Auth "github.com/AntonGudimov/todolist/services/iam/internal/transport/http/v1/auth"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(
	authHandlerV1 *v1Auth.AuthHandler,
	jwksHandler *jwks.JWKSHandler,
) httpserver.RouteRegistrar {
	return func(router *gin.Engine) {
		router.GET("/.well-known/jwks.json", jwksHandler.JWKS)

		v1RouterGroup := router.Group("/api").Group("/v1")
		v1.RegisterRouters(v1RouterGroup, authHandlerV1)
	}
}
