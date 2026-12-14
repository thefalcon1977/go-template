package configs

import (
    "fmt"
    "os"

    "github.com/caarlos0/env/v11"
    "github.com/joho/godotenv"
)

type Config struct {
    Environment string `env:"APP_ENV" envDefault:"development"`

    Server   ServerConfig   `envPrefix:"SERVER_"`
    Database DatabaseConfig `envPrefix:"DB_"`
    Logger   LoggerConfig   `envPrefix:"LOG_"`
}

type ServerConfig struct {
    Host string `env:"HOST" envDefault:"0.0.0.0"`
    Port string `env:"PORT" envDefault:"8080"`
}

type DatabaseConfig struct {
    URL string `env:"URL,required"`
}

type LoggerConfig struct {
    Level  string `env:"LEVEL" envDefault:"info"`
    Format string `env:"FORMAT" envDefault:"json"`
}

func Load() (*Config, error) {
    // Load local .env when available.
    // Production can use injected environment variables.
    if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
        return nil, fmt.Errorf("load .env: %w", err)
    }

    cfg, err := env.ParseAs[Config]()
    if err != nil {
        return nil, fmt.Errorf("parse configuration: %w", err)
    }

    return &cfg, nil
}