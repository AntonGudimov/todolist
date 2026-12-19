package configs

import (
	"time"

	"github.com/AntonGudimov/todolist/libs/httpserver"
	"github.com/AntonGudimov/todolist/libs/logging"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	ShutdownTimeout time.Duration `env:"SHUTDOWN_TIMEOUT"`
	Host            httpserver.HostConfig
	Logger          logging.Config
}

func NewConfig() (*Config, error) {
	var config Config
	err := cleanenv.ReadEnv(&config)
	return &config, err
}
