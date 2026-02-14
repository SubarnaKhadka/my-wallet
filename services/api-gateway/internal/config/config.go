package config

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	Server            ServerConfig
	App               AppConfig
	GRPCServiceConfig GRPCServiceConfig
}

type ServerConfig struct {
	Port         string        `env:"SERVER_PORT" envDefault:"8080"`
	Host         string        `env:"SERVER_HOST" envDefault:"localhost"`
	ReadTimeout  time.Duration `env:"SERVER_READ_TIMEOUT" envDefault:"30s"`
	WriteTimeout time.Duration `env:"SERVER_WRITE_TIMEOUT" envDefault:"30s"`
	IdleTimeout  time.Duration `env:"SERVER_IDLE_TIMEOUT" envDefault:"60s"`
}

type GRPCServiceConfig struct {
	UserAddr        string `env:"USER_SERVICE_ADDR"`
	TransactionAddr string `env:"TRANSACTION_SERVICE_ADDR"`
	AccountAddr     string `env:"ACCOUNT_SERVICE_ADDR"`
}

type AppConfig struct {
	Name        string `env:"APP_NAME" envDefault:"GuffShop"`
	Environment string `env:"APP_ENV" envDefault:"development"`
	Debug       bool   `env:"APP_DEBUG" envDefault:"true"`
	LogLevel    string `env:"APP_LOG_LEVEL" envDefault:"info"`
}

var cfg *Config

func Load() *Config {
	if cfg != nil {
		return cfg
	}

	if err := godotenv.Load(); err != nil {
		fmt.Printf("Warning: Could not load .env file: %v\n", err)
	}

	cfg = &Config{}
	if err := env.ParseWithOptions(cfg, env.Options{}); err != nil {
		panic(fmt.Sprintf("Failed to parse environment variables: %v", err))
	}

	if err := validateConfig(cfg); err != nil {
		panic(fmt.Sprintf("Configuration validation failed: %v", err))
	}

	fmt.Println("Configuration loaded:", cfg)

	return cfg
}

func Get() *Config {
	return Load()
}

func validateConfig(cfg *Config) error {
	if cfg.Server.Port == "" {
		return fmt.Errorf("server port is required")
	}
	return nil
}

func IsDevelopment() bool {
	return Get().App.Environment == "development"
}

func IsProduction() bool {
	return Get().App.Environment == "production"
}

func GetServerAddress() string {
	server := Load().Server
	return fmt.Sprintf("%s:%s", server.Host, server.Port)
}
