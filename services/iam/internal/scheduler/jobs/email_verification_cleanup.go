package jobs

import (
	"context"
	"github.com/AntonGudimov/todolist/services/iam/internal/configs"
	"github.com/AntonGudimov/todolist/services/iam/internal/scheduler"
	"github.com/AntonGudimov/todolist/services/iam/internal/usecase"
	"log/slog"
)

func GetEmailVerificationCleanUpJob(
	ctx context.Context,
	emailVerificationCleanup *usecase.EmailVerificationCleanup,
	config configs.EmailVerifcationCleanUpConfig,
	logger *slog.Logger,
) scheduler.Job {
	jobName := "email verification cleaner"
	return scheduler.Job{
		Name:     jobName,
		Logger:   logger.With(slog.String("job", jobName)),
		Interval: config.Interval,
		Run:      emailVerificationCleanup.Execute,
	}
}
