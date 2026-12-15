package configs

import (
	"time"

	"github.com/AntonGudimov/todolist/pkg/httpserver"
	"github.com/AntonGudimov/todolist/pkg/logging"
	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT"`
	Database        DatabaseConfig
	Host            httpserver.Config
	Logger          logging.LoggerConfig
}

func NewConfig() (*Config, error) {
	var config Config

	err := cleanenv.ReadEnv(&config)
	return &config, err
}
