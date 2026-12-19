package jobs

import (
	"context"

	"github.com/AntonGudimov/todolist/libs/scheduler"
	"github.com/AntonGudimov/todolist/services/iam/internal/configs"
	"github.com/AntonGudimov/todolist/services/iam/internal/domain"
)

func GetKeyReloaderJob(
	keystore domain.KeyStore,
	config configs.KeyReloaderConfig,
) scheduler.Job {
	return scheduler.Job{
		Name:     "key reloader",
		Interval: config.Interval,
		Run: func(ctx context.Context) error {
			return keystore.Reload()
		},
	}
}
