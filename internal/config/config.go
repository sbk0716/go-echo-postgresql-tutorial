package config

import (
	"fmt"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	ServerPort string `env:"SERVER_PORT" env-default:"8080"`
	AppEnv     string `env:"APP_ENV" env-default:"development"`

	DBHost    string `env:"DB_HOST" env-default:"localhost"`
	DBPort    string `env:"DB_PORT" env-default:"5432"`
	DBUser    string `env:"DB_USER" env-default:"postgres"`
	DBPass    string `env:"DB_PASSWORD" env-default:"postgres"`
	DBName    string `env:"DB_NAME" env-default:"todo_db"`
	DBSSLMode string `env:"DB_SSLMODE" env-default:"disable"`
}

func Load() (Config, error) {
	var cfg Config
	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) DBURL() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		c.DBUser, c.DBPass, c.DBHost, c.DBPort, c.DBName, c.DBSSLMode,
	)
}
