package jobs

import (
	"github.com/AntonGudimov/todolist/libs/scheduler"
	"github.com/AntonGudimov/todolist/services/iam/internal/configs"
	"github.com/AntonGudimov/todolist/services/iam/internal/usecase"
)

func GetEmailVerificationCleanUpJob(
	emailVerificationCleanup *usecase.EmailVerificationCleanup,
	config configs.EmailVerifcationCleanUpConfig,
) scheduler.Job {
	return scheduler.Job{
		Name:     "email verification cleaner",
		Interval: config.Interval,
		Run:      emailVerificationCleanup.Execute,
	}
}
