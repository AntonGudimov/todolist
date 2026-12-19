package usecase

import (
	"errors"
	"github.com/AntonGudimov/todolist/services/iam/internal/domain"
	"time"

	"github.com/google/uuid"
)

func (s *JobSuite) TestExecuteBatchOk() {
	utcNow := time.Now().UTC()
	expiredTime := utcNow
	validTime := utcNow.Add(24 * time.Hour)
	expiredIds := []uuid.UUID{uuid.New(), uuid.New()}
	validIds := []uuid.UUID{uuid.New(), uuid.New()}
	expiredEmailVerifications := map[uuid.UUID]*domain.EmailVerification{
		expiredIds[0]: {
			ID:        expiredIds[0],
			UserID:    uuid.New(),
			Token:     "test token",
			ExpiresAt: expiredTime,
			UsedAt:    nil,
		},
		expiredIds[1]: {
			ID:        expiredIds[1],
			UserID:    uuid.New(),
			Token:     "test token",
			ExpiresAt: expiredTime,
			UsedAt:    nil,
		},
	}
	validEmailVerifications := map[uuid.UUID]*domain.EmailVerification{
		validIds[0]: {
			ID:        validIds[0],
			UserID:    uuid.New(),
			Token:     "test token",
			ExpiresAt: validTime,
			UsedAt:    nil,
		},
		validIds[1]: {
			ID:        validIds[1],
			UserID:    uuid.New(),
			Token:     "test token",
			ExpiresAt: validTime,
			UsedAt:    nil,
		},
	}
	for id, emailVerification := range expiredEmailVerifications {
		s.uow.Db.EmailVerifications[id] = emailVerification
	}
	for id, emailVerification := range validEmailVerifications {
		s.uow.Db.EmailVerifications[id] = emailVerification
	}
	err := s.emailVerificationCleanUp.Execute(s.ctx)
	s.Require().NoError(err)

	for id := range s.uow.Db.EmailVerifications {
		s.Assert().Contains(validEmailVerifications, id)
	}
	expectedCallCount := len(expiredEmailVerifications)/s.emailVerificationCleanUpConfig.BatchSize + 1
	s.Assert().Equal(expectedCallCount, s.uow.AuthRepo.CleanupEmailVerificationsCallCount)
}

func (s *JobSuite) TestExecuteError() {
	s.uow.AuthRepo.CleanupEmailVerificationsErr = errors.New("test error")
	err := s.emailVerificationCleanUp.Execute(s.ctx)
	s.Assert().Error(err)
}
