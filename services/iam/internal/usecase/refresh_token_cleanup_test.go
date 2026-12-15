package usecase

import (
	"errors"
	"github.com/AntonGudimov/todolist/services/iam/internal/domain"
	"time"

	"github.com/google/uuid"
)

func (s *JobSuite) TestRefreshTokenCleanupBatchOk() {
	utcNow := time.Now().UTC()
	expiredTime := utcNow
	validTime := utcNow.Add(24 * time.Hour)
	expiredIds := []uuid.UUID{uuid.New(), uuid.New()}
	validIds := []uuid.UUID{uuid.New(), uuid.New()}
	expiredRefreshTokens := map[uuid.UUID]*domain.RefreshToken{
		expiredIds[0]: {
			ID:        expiredIds[0],
			UserID:    uuid.New(),
			FamilyID:  uuid.New(),
			TokenHash: "test token",
			ExpiresAt: expiredTime,
			RevokedAt: nil,
		},
		expiredIds[1]: {
			ID:        expiredIds[1],
			UserID:    uuid.New(),
			FamilyID:  uuid.New(),
			TokenHash: "test token",
			ExpiresAt: expiredTime,
			RevokedAt: nil,
		},
	}
	validRefreshTokens := map[uuid.UUID]*domain.RefreshToken{
		validIds[0]: {
			ID:        validIds[0],
			UserID:    uuid.New(),
			FamilyID:  uuid.New(),
			TokenHash: "test token",
			ExpiresAt: validTime,
			RevokedAt: nil,
		},
		validIds[1]: {
			ID:        validIds[1],
			UserID:    uuid.New(),
			FamilyID:  uuid.New(),
			TokenHash: "test token",
			ExpiresAt: validTime,
			RevokedAt: nil,
		},
	}
	for id, refreshToken := range expiredRefreshTokens {
		s.uow.Db.RefreshTokens[id] = refreshToken
	}
	for id, refreshToken := range validRefreshTokens {
		s.uow.Db.RefreshTokens[id] = refreshToken
	}
	err := s.refreshTokenCleanup.Execute(s.ctx)
	s.Require().NoError(err)

	for id := range s.uow.Db.RefreshTokens {
		s.Assert().Contains(validRefreshTokens, id)
	}
	expectedCallCount := len(expiredRefreshTokens)/s.refreshTokenCleanupConfig.BatchSize + 1
	s.Assert().Equal(expectedCallCount, s.uow.AuthRepo.CleanupRefreshTokensCallCount)
}

func (s *JobSuite) TestRefreshTokenCleanupBatchError() {
	s.uow.AuthRepo.CleanupRefreshTokensErr = errors.New("test error")
	err := s.refreshTokenCleanup.Execute(s.ctx)
	s.Assert().Error(err)
}
