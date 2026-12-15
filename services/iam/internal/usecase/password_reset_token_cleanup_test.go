package usecase

import (
	"errors"
	"github.com/AntonGudimov/todolist/services/iam/internal/domain"
	"time"

	"github.com/google/uuid"
)

func (s *JobSuite) TestPasswordResetTokenCleanupBatchOk() {
	utcNow := time.Now().UTC()
	expiredTime := utcNow
	validTime := utcNow.Add(24 * time.Hour)
	expiredIds := []uuid.UUID{uuid.New(), uuid.New()}
	validIds := []uuid.UUID{uuid.New(), uuid.New()}
	expiredPasswordResetTokens := map[uuid.UUID]*domain.PasswordResetToken{
		expiredIds[0]: {
			ID:        expiredIds[0],
			UserID:    uuid.New(),
			TokenHash: "test token",
			ExpiresAt: expiredTime,
			RevokedAt: nil,
			UsedAt:    nil,
		},
		expiredIds[1]: {
			ID:        expiredIds[1],
			UserID:    uuid.New(),
			TokenHash: "test token",
			ExpiresAt: expiredTime,
			RevokedAt: nil,
			UsedAt:    nil,
		},
	}
	validPasswordResetTokens := map[uuid.UUID]*domain.PasswordResetToken{
		validIds[0]: {
			ID:        validIds[0],
			UserID:    uuid.New(),
			TokenHash: "test token",
			ExpiresAt: validTime,
			RevokedAt: nil,
			UsedAt:    nil,
		},
		validIds[1]: {
			ID:        validIds[1],
			UserID:    uuid.New(),
			TokenHash: "test token",
			ExpiresAt: validTime,
			RevokedAt: nil,
			UsedAt:    nil,
		},
	}
	for id, passwordResetToken := range expiredPasswordResetTokens {
		s.uow.Db.PasswordResetTokens[id] = passwordResetToken
	}
	for id, passwordResetToken := range validPasswordResetTokens {
		s.uow.Db.PasswordResetTokens[id] = passwordResetToken
	}
	err := s.passwordResetTokenCleanup.Execute(s.ctx)
	s.Require().NoError(err)

	for id := range s.uow.Db.PasswordResetTokens {
		s.Assert().Contains(validPasswordResetTokens, id)
	}
	expectedCallCount := len(expiredPasswordResetTokens)/s.passwordResetTokenCleanupConfig.BatchSize + 1
	s.Assert().Equal(expectedCallCount, s.uow.AuthRepo.CleanupPasswordResetTokensCallCount)
}

func (s *JobSuite) TestPasswordResetTokenCleanupBatchError() {
	s.uow.AuthRepo.CleanupPasswordResetTokensErr = errors.New("test error")
	err := s.passwordResetTokenCleanup.Execute(s.ctx)
	s.Assert().Error(err)
}
