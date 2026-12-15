package configs

import "fmt"

type DatabaseConfig struct {
	DatabaseUser     string `env:"TODOLIST_DATABASE_USER"`
	DatabasePassword string `env:"TODOLIST_DATABASE_PASSWORD"`
	DatabaseHost     string `env:"TODOLIST_DATABASE_HOST"`
	DatabasePort     int    `env:"TODOLIST_DATABASE_PORT"`
	DatabaseName     string `env:"TODOLIST_DATABASE_NAME"`
}

func (c *DatabaseConfig) GetURL() string {
	return fmt.Sprintf(
		"postgres://%v:%v@%v:%v/%v",
		c.DatabaseUser,
		c.DatabasePassword,
		c.DatabaseHost,
		c.DatabasePort,
		c.DatabaseName,
	)
}
