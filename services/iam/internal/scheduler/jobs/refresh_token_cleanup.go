package jobs

import (
	"github.com/AntonGudimov/todolist/libs/scheduler"
	"github.com/AntonGudimov/todolist/services/iam/internal/configs"
	"github.com/AntonGudimov/todolist/services/iam/internal/usecase"
)

func GetRefreshTokenCleanUpJob(
	refreshTokenCleanup *usecase.RefreshTokenCleanup,
	config configs.RefreshTokenCleanUpConfig,
) scheduler.Job {
	return scheduler.Job{
		Name:     "refresh token cleaner",
		Interval: config.Interval,
		Run:      refreshTokenCleanup.Execute,
	}
}
