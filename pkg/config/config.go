package config

import (
	"fmt"
	"os"
	"time"

	"github.com/knadh/koanf/parsers/dotenv"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

type Config struct {
	// Service Configuration
	ServerAddr string `koanf:"SERVER_ADDR"`
	ServerPort int    `koanf:"SERVER_PORT"`
	ServerLog  string `koanf:"SERVER_LOG"`

	// Database Configuration
	DBHost     string `koanf:"DB_HOST"`
	DBPort     int    `koanf:"DB_PORT"`
	DBUser     string `koanf:"DB_USER"`
	DBPass     string `koanf:"DB_PASS"`
	DBName     string `koanf:"DB_NAME"`
	DBTimeZone string `koanf:"DB_TIME_ZONE"`

	// JWT Configuration
	JwtSecret   string        `koanf:"JWT_SECRET"`
	JwtDuration time.Duration `koanf:"JWT_DURATION"`
}

func (c Config) GetListenAddress() string {
	return fmt.Sprintf("%s:%d", c.ServerAddr, c.ServerPort)
}

func (c Config) GetGormAddress() string {
	return fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%d sslmode=disable TimeZone=%s",
		c.DBHost,
		c.DBUser,
		c.DBPass,
		c.DBName,
		c.DBPort,
		c.DBTimeZone,
	)
}

func ParseConfig() (*Config, error) {
	k := koanf.New(".")

	if _, err := os.Stat(".env"); err == nil {
		if err := k.Load(file.Provider(".env"), dotenv.Parser()); err != nil {
			return nil, fmt.Errorf("error loading .env file: %v", err)
		}
	}

	if err := k.Load(env.Provider("", ".", func(s string) string { return s }), nil); err != nil {
		return nil, fmt.Errorf("error loading environment: %v", err)
	}

	var config Config

	if err := k.Unmarshal("", &config); err != nil {
		return nil, fmt.Errorf("failed to read .env file: %v", err)
	}

	return &config, nil
}
