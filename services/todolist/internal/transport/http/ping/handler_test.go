package ping

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type PingHandlerSuite struct {
	suite.Suite
	router *gin.Engine
}

func (s *PingHandlerSuite) SetupTest() {
	gin.SetMode(gin.TestMode)
	handler := NewPingHandler()
	s.router = gin.New()
	s.router.GET("/ping", handler.Ping)
}

func (s *PingHandlerSuite) TestPingOK() {
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	rec := httptest.NewRecorder()
	s.router.ServeHTTP(rec, req)

	assert.Equal(s.T(), http.StatusOK, rec.Code)
	assert.JSONEq(s.T(), `{"message": "pong"}`, rec.Body.String())
}

func TestPingHandlerSuite(t *testing.T) {
	suite.Run(t, new(PingHandlerSuite))
}
