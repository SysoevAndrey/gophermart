package config

import (
	"flag"
	"fmt"
	"strings"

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
	flag.StringVar(&Config.AuthKey, "k", "example-key", "authentication key")
	flag.Parse()

	err := env.Parse(&Config)
	if err != nil {
		return err
	}

	if !strings.HasPrefix(Config.AccrualSystemAddress, "http://") {
		Config.AccrualSystemAddress = fmt.Sprintf("http://%s", Config.AccrualSystemAddress)
	}

	return nil
}
