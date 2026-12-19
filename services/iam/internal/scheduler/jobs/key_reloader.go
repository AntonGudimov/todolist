package jobs

import (
	"context"
	"github.com/AntonGudimov/todolist/services/iam/internal/configs"
	"github.com/AntonGudimov/todolist/services/iam/internal/domain"
	"github.com/AntonGudimov/todolist/services/iam/internal/scheduler"
	"log/slog"
)

func GetKeyReloaderJob(ctx context.Context, keystore domain.KeyStore, config configs.KeyReloaderConfig, logger *slog.Logger) scheduler.Job {
	jobName := "key reloader"
	return scheduler.Job{
		Name:     jobName,
		Logger:   logger.With(slog.String("job", jobName)),
		Interval: config.Interval,
		Run: func(ctx context.Context) error {
			return keystore.Reload()
		},
	}
}
