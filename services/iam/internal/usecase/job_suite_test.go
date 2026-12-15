package usecase

import (
	"context"
	"github.com/AntonGudimov/todolist/services/iam/internal/configs"
	"github.com/AntonGudimov/todolist/services/iam/internal/testutil/fakes"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/suite"
)

type JobSuite struct {
	suite.Suite
	uow                            *fakes.FakeUnitOfWork
	emailVerificationCleanUp       EmailVerificationCleanup
	emailVerificationCleanUpConfig configs.EmailVerifcationCleanUpConfig

	passwordResetTokenCleanup       PasswordResetCleanup
	passwordResetTokenCleanupConfig configs.PasswordResetTokenCleanUpConfig

	refreshTokenCleanup       RefreshTokenCleanup
	refreshTokenCleanupConfig configs.RefreshTokenCleanUpConfig

	logger *slog.Logger
	ctx    context.Context
}

func (s *JobSuite) SetupTest() {
	db := fakes.NewFakeDB()
	uow := fakes.NewFakeUnitOfWork(db)
	s.logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	s.ctx = context.Background()
	s.uow = uow
	s.emailVerificationCleanUpConfig = configs.EmailVerifcationCleanUpConfig{
		Interval:  time.Hour,
		BatchSize: 1,
	}
	s.emailVerificationCleanUp = *NewEmailVerificationCleanup(uow, s.emailVerificationCleanUpConfig, s.logger)

	s.passwordResetTokenCleanupConfig = configs.PasswordResetTokenCleanUpConfig{
		Interval:  time.Hour,
		BatchSize: 1,
	}
	s.passwordResetTokenCleanup = *NewPasswordResetCleanup(uow, s.passwordResetTokenCleanupConfig, s.logger)

	s.refreshTokenCleanupConfig = configs.RefreshTokenCleanUpConfig{
		Interval:  time.Hour,
		BatchSize: 1,
	}
	s.refreshTokenCleanup = *NewRefreshTokenCleanup(uow, s.refreshTokenCleanupConfig, s.logger)
}

func (s *JobSuite) TearDownTest() {
	s.uow.Db.Clear()
}

func TestJobSuite(t *testing.T) {
	suite.Run(t, new(JobSuite))
}
