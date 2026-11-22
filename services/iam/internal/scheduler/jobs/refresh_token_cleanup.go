package jobs

import (
	"context"
	"log/slog"
	"todolist/internal/configs"
	"todolist/internal/scheduler"
	"todolist/internal/usecase"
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
