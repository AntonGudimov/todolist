package configs

import (
	"time"

	"github.com/AntonGudimov/todolist/pkg/httpserver"
	"github.com/AntonGudimov/todolist/pkg/logging"
	"github.com/ilyakaznacheev/cleanenv"
)

type HostConfig = httpserver.Config
type LoggerConfig = logging.LoggerConfig

type Config struct {
	ShutdownTimeout                 time.Duration `env:"SHUTDOWN_TIMEOUT"`
	Database                        DatabaseConfig
	Host                            HostConfig
	Email                           EmailConfig
	Auth                            AuthConfig
	JWT                             JWTConfig
	KeyStore                        KeyStoreConfig
	KeyReloader                     KeyReloaderConfig
	EmailVerifcationCleanup         EmailVerifcationCleanUpConfig
	PasswordResetTokenCleanUpConfig PasswordResetTokenCleanUpConfig
	RefreshTokenCleanUpConfig       RefreshTokenCleanUpConfig
	Logger                          LoggerConfig
}

func NewConfig() (*Config, error) {
	var config Config

	err := cleanenv.ReadEnv(&config)
	return &config, err
}
