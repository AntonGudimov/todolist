package mocks

import (
	"context"
	"github.com/AntonGudimov/todolist/services/iam/internal/usecase"

	"github.com/stretchr/testify/mock"
)

type MockJWKSService struct {
	mock.Mock
}

func NewMockJWKSService() *MockJWKSService {
	return &MockJWKSService{}
}

func (m *MockJWKSService) GetJWKS(ctx context.Context) (usecase.JWKS, error) {
	args := m.Called(ctx)
	result, _ := args.Get(0).(usecase.JWKS)
	return result, args.Error(1)
}
