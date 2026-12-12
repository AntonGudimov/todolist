package jwks

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *JWKSHandler) JWKS(c *gin.Context) {
	keySet, keySetErr := h.jwksService.GetJWKS(c.Request.Context())
	if keySetErr != nil {
		h.logger.ErrorContext(
			c.Request.Context(),
			"get JWKS operation failed",
			slog.String("error", keySetErr.Error()),
		)
		c.JSON(
			http.StatusInternalServerError,
			gin.H{"error": "Something went wrong"},
		)
		return
	}
	c.JSON(http.StatusOK, keySet)
}
