package jobs

import (
	"github.com/AntonGudimov/todolist/libs/scheduler"
	"github.com/AntonGudimov/todolist/services/iam/internal/configs"
	"github.com/AntonGudimov/todolist/services/iam/internal/usecase"
)

func GetPasswordResetTokenCleanUpJob(
	passwordResetTokenCleanup *usecase.PasswordResetCleanup,
	config configs.PasswordResetTokenCleanUpConfig,
) scheduler.Job {
	return scheduler.Job{
		Name:     "password reset token cleaner",
		Interval: config.Interval,
		Run:      passwordResetTokenCleanup.Execute,
	}
}
