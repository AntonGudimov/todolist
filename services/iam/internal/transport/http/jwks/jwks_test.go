package jwks

import (
	"encoding/json"
	"errors"
	"github.com/AntonGudimov/todolist/services/iam/internal/testutil/mocks"
	"github.com/AntonGudimov/todolist/services/iam/internal/transport/http/middleware"
	"github.com/AntonGudimov/todolist/services/iam/internal/usecase"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

type JWKSHandlerSuite struct {
	suite.Suite

	mockJWKSService *mocks.MockJWKSService
	router          *gin.Engine
}

func (s *JWKSHandlerSuite) SetupTest() {
	mockJWKSService := mocks.NewMockJWKSService()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := NewJWKSHandler(mockJWKSService, logger)

	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET(
		"/.well-known/jwks.json",
		middleware.RequestIDMiddleware(),
		middleware.SlogMiddleware(logger),
		handler.JWKS,
	)

	s.mockJWKSService = mockJWKSService
	s.router = router
}

func (s *JWKSHandlerSuite) TestJWKSOK() {
	expectedJWKS := usecase.JWKS{
		Keys: []usecase.JWK{
			{
				Kty: "EC",
				Kid: "ecdsa-2026-09",
				Use: "sig",
				Alg: "ES512",
				Crv: "P-521",
				X:   "ec-x",
				Y:   "ec-y",
			},
			{
				Kty: "RSA",
				Kid: "rsa-2026-08",
				Use: "sig",
				Alg: "RS512",
				N:   "rsa-n",
				E:   "AQAB",
			},
		},
	}
	s.mockJWKSService.On("GetJWKS", mock.Anything).Return(expectedJWKS, nil).Once()

	req := httptest.NewRequest(http.MethodGet, "/.well-known/jwks.json", nil)
	rec := httptest.NewRecorder()
	s.router.ServeHTTP(rec, req)

	s.Assert().Equal(http.StatusOK, rec.Code)
	s.Assert().NotEmpty(rec.Header().Get("X-Request-ID"))
	s.Assert().Empty(rec.Header().Get("Cache-Control"))

	var response map[string]any
	s.Require().NoError(json.Unmarshal(rec.Body.Bytes(), &response))
	expectedBody, err := json.Marshal(expectedJWKS)
	s.Require().NoError(err)
	s.Assert().JSONEq(string(expectedBody), rec.Body.String())
	s.mockJWKSService.AssertExpectations(s.T())
}

func (s *JWKSHandlerSuite) TestJWKSServiceErr() {
	s.mockJWKSService.On(
		"GetJWKS",
		mock.Anything,
	).Return(usecase.JWKS{}, errors.New("internal server error")).Once()

	req := httptest.NewRequest(http.MethodGet, "/.well-known/jwks.json", nil)
	rec := httptest.NewRecorder()
	s.router.ServeHTTP(rec, req)

	s.Assert().Equal(http.StatusInternalServerError, rec.Code)
	s.Assert().JSONEq(`{"error": "Something went wrong"}`, rec.Body.String())
	s.mockJWKSService.AssertExpectations(s.T())
}

func TestJWKSHandlerSuite(t *testing.T) {
	suite.Run(t, new(JWKSHandlerSuite))
}
