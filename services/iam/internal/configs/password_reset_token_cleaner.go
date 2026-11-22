package configs

import "time"

type PasswordResetTokenCleanUpConfig struct {
	Interval  time.Duration `env:"PASSWORD_RESET_TOKEN_CLEAN_UP_INTERVAL"`
	BatchSize int           `env:"PASSWORD_RESET_TOKEN_CLEAN_UP_BATCH_SIZE"`
}
