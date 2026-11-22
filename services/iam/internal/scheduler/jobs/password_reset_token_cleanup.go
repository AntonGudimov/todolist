package jobs

import (
	"context"
	"log/slog"
	"todolist/internal/configs"
	"todolist/internal/scheduler"
	"todolist/internal/usecase"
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
