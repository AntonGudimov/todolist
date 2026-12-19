package jobs

import (
	"context"
	"github.com/AntonGudimov/todolist/services/iam/internal/configs"
	"github.com/AntonGudimov/todolist/services/iam/internal/scheduler"
	"github.com/AntonGudimov/todolist/services/iam/internal/usecase"
	"log/slog"
)

func GetRefreshTokenCleanUpJob(
	ctx context.Context,
	refreshTokenCleanup *usecase.RefreshTokenCleanup,
	config configs.RefreshTokenCleanUpConfig,
	logger *slog.Logger,
) scheduler.Job {
	jobName := "refresh token cleaner"
	return scheduler.Job{
		Name:     jobName,
		Logger:   logger.With(slog.String("job", jobName)),
		Interval: config.Interval,
		Run:      refreshTokenCleanup.Execute,
	}
}
