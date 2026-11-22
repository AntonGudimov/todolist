package configs

import "time"

type RefreshTokenCleanUpConfig struct {
	Interval  time.Duration `env:"REFRESH_TOKEN_CLEAN_UP_INTERVAL"`
	BatchSize int           `env:"REFRESH_TOKEN_CLEAN_UP_BATCH_SIZE"`
}
