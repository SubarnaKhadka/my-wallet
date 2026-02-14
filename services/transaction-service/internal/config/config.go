package config

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	Database          DBConfig     `envPrefix:"DB_"`
	Server            ServerConfig `envPrefix:"SERVER_"`
	App               AppConfig    `envPrefix:"APP_"`
	GRPCServiceConfig GRPCServiceConfig
	Kafka             KafkaConfig
}

type DBConfig struct {
	User           string        `env:"USER"`
	Password       string        `env:"PASSWORD"`
	Driver         string        `env:"DRIVER" envDefault:"postgres"`
	Name           string        `env:"NAME"`
	Host           string        `env:"HOST" envDefault:"localhost"`
	Port           string        `env:"PORT" envDefault:"5432"`
	SSLMode        string        `env:"SSLMODE" envDefault:"disable"`
	DBMaxOpenConns int           `env:"MAX_OPEN_CONNS" envDefault:"20"`
	DBMaxIdleConns int           `env:"MAX_IDLE_CONNS" envDefault:"5"`
	DBConnMaxLife  time.Duration `env:"CONN_MAX_LIFE" envDefault:"5m"`
}

type ServerConfig struct {
	Port string `env:"PORT" envDefault:"50053"`
}

type GRPCServiceConfig struct {
	WalletAddr     string `env:"WALLET_SERVICE_ADDR"`
	AccountingAddr string `env:"ACCOUNTING_SERVICE_ADDR"`
}

type AppConfig struct {
	Name        string `env:"NAME" envDefault:"GuffShop"`
	Environment string `env:"ENV" envDefault:"development"`
	Debug       bool   `env:"DEBUG" envDefault:"true"`
	LogLevel    string `env:"LOG_LEVEL" envDefault:"info"`
}

type KafkaConfig struct {
	Broker string `env:"KAFKA_BROKER"`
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

func LoadDatabaseConfig() DBConfig {
	return Load().Database
}

func Get() *Config {
	return Load()
}

func validateConfig(cfg *Config) error {
	if cfg.Database.Name == "" {
		return fmt.Errorf("database name is required")
	}
	if cfg.Database.Host == "" {
		return fmt.Errorf("database host is required")
	}
	if cfg.Database.Port == "" {
		return fmt.Errorf("database port is required")
	}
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

func GetDatabaseDSN() string {
	db := Load().Database
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=UTC",
		db.Host, db.Port, db.User, db.Password, db.Name, db.SSLMode,
	)
}
