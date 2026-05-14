package config

import (
	"fmt"
	"os"
)

const defaultHTTPAddr = ":8080"

// Config настройки процесса из переменных окружения.
type Config struct {
	DatabaseURL string
	HTTPAddr    string
}

// Load читает обязательные и опциональные переменные. DATABASE_URL обязателен.
func Load() (Config, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return Config{}, fmt.Errorf("не задана переменная DATABASE_URL")
	}
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = defaultHTTPAddr
	}
	return Config{
		DatabaseURL: dsn,
		HTTPAddr:    addr,
	}, nil
}
