package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	App   AppConfig
	Kafka KafkaConfig
}

type AppConfig struct {
	Name        string `env:"APP_NAME" envDefault:"GuffShop"`
	Environment string `env:"APP_ENV" envDefault:"development"`
	Debug       bool   `env:"APP_DEBUG" envDefault:"true"`
	LogLevel    string `env:"APP_LOG_LEVEL" envDefault:"info"`
}

type KafkaConfig struct {
	Broker             string `env:"KAFKA_BROKER"`
	KafkaConsumerGroup string `env:"KAFKA_CONSUMER_GROUP"`
	KafkaTopics        string `env:"KAFKA_TOPICS"`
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
	if cfg.Kafka.Broker == "" {
		return fmt.Errorf("kafka broker is required")
	}
	return nil
}

func IsDevelopment() bool {
	return Get().App.Environment == "development"
}

func IsProduction() bool {
	return Get().App.Environment == "production"
}
