package jobs

import (
	"context"
	"github.com/AntonGudimov/todolist/services/iam/internal/configs"
	"github.com/AntonGudimov/todolist/services/iam/internal/scheduler"
	"github.com/AntonGudimov/todolist/services/iam/internal/usecase"
	"log/slog"
)

func GetPasswordResetTokenCleanUpJob(
	ctx context.Context,
	passwordResetTokenCleanup *usecase.PasswordResetCleanup,
	config configs.PasswordResetTokenCleanUpConfig,
	logger *slog.Logger,
) scheduler.Job {
	jobName := "password reset token cleaner"
	return scheduler.Job{
		Name:     jobName,
		Logger:   logger.With(slog.String("job", jobName)),
		Interval: config.Interval,
		Run:      passwordResetTokenCleanup.Execute,
	}
}
