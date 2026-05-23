package config

import (
	"fmt"
	"github.com/spf13/viper"
)

type Config struct {
	ServerPort string `mapstructure:"SERVER_PORT"`
	DBHost     string `mapstructure:"DB_HOST"`
	DBPort     string `mapstructure:"DB_PORT"`
	DBUser     string `mapstructure:"DB_USER"`
	DBPassword string `mapstructure:"DB_PASSWORD"`
	DBName     string `mapstructure:"DB_NAME"`
	LogLevel   string `mapstructure:"LOG_LEVEL"`
}

func Load() (*Config, error) {
	viper.SetConfigFile(".env")
	viper.AutomaticEnv()
	if err := viper.ReadInConfig(); err != nil {
		// .env файл необязателен, читаем переменные окружения
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
	}

	cfg := &Config{}
	if err := viper.Unmarshal(cfg); err != nil {
		return nil, err
	}

	setDefaults(cfg)
	return cfg, nil
}

func setDefaults(cfg *Config) {
	if cfg.ServerPort == "" { cfg.ServerPort = "8080" }
	if cfg.DBHost == "" { cfg.DBHost = "localhost" }
	if cfg.DBPort == "" { cfg.DBPort = "5432" }
	if cfg.DBUser == "" { cfg.DBUser = "postgres" }
	if cfg.DBPassword == "" { cfg.DBPassword = "postgres" }
	if cfg.DBName == "" { cfg.DBName = "subscriptions" }
	if cfg.LogLevel == "" { cfg.LogLevel = "info" }
}

func (c *Config) DSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName)
}