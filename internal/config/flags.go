package config

import (
	"flag"
	"fmt"

	"github.com/SysoevAndrey/gophermart/internal/model"
	"github.com/caarlos0/env"
)

var Config struct {
	RunAddress           string `env:"RUN_ADDRESS"`
	DatabaseURI          string `env:"DATABASE_URI"`
	AccrualSystemAddress string `env:"ACCRUAL_SYSTEM_ADDRESS"`
	LogLevel             string `env:"LOG_LEVEL"`
	AuthKey              string `env:"AUTH_KEY"`
}

func ParseFlags() error {
	flag.StringVar(&Config.RunAddress, "a", "localhost:8080", "host to run app server")
	flag.StringVar(&Config.DatabaseURI, "d", "", "database uri")
	flag.StringVar(&Config.AccrualSystemAddress, "r", "localhost:8081", "host to accrual server")
	flag.StringVar(&Config.LogLevel, "l", "info", "log level")
	flag.StringVar(&Config.AuthKey, "k", "", "authentication key")
	flag.Parse()

	err := env.Parse(&Config)
	if err != nil {
		return err
	}

	if len(Config.AuthKey) == 0 {
		return fmt.Errorf("key must not be empty: %w", model.ErrInvalidValue)
	}

	return nil
}
