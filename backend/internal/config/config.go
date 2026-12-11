package config

import (
	"log/slog"

	"github.com/caarlos0/env/v6"
	"github.com/joho/godotenv"
)

type Config struct {
	Env           string `env:"ENV"`
	DbURL         string `env:"DATABASE_URL"`
	WebhookSecret string `env:"WEBHOOK_SECRET"`
}

func LoadConfig() (config *Config, err error) {
	if err := godotenv.Load(); err != nil {
		slog.Warn("error loading env", "error", err)
		return nil, err
	}

	config = &Config{}
	if err := env.Parse(config); err != nil {
		slog.Warn("failed parsing env", "error", err)
		return nil, err
	}

	return config, nil
}
