package configs

import (
	"time"

	"github.com/AntonGudimov/todolist/libs/httpserver"
	"github.com/AntonGudimov/todolist/libs/logging"
	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	ShutdownTimeout                 time.Duration `env:"SHUTDOWN_TIMEOUT"`
	Database                        DatabaseConfig
	Host                            httpserver.HostConfig
	Email                           EmailConfig
	Auth                            AuthConfig
	JWT                             JWTConfig
	KeyStore                        KeyStoreConfig
	KeyReloader                     KeyReloaderConfig
	EmailVerifcationCleanup         EmailVerifcationCleanUpConfig
	PasswordResetTokenCleanUpConfig PasswordResetTokenCleanUpConfig
	RefreshTokenCleanUpConfig       RefreshTokenCleanUpConfig
	Logger                          logging.Config
}

func NewConfig() (*Config, error) {
	var config Config

	err := cleanenv.ReadEnv(&config)
	return &config, err
}
