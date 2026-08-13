package config

import (
	"os"
	"strings"

	"github.com/caarlos0/env/v11"
)

type ENV = string

const (
	ENV_DEV  ENV = "ENV_DEV"
	ENV_TEST ENV = "ENV_TEST"
	ENV_PROD ENV = "ENV_PROD"
)

// Config хранит конфигурацию приложения
type Config struct {
	BASEcfg ConfigBase

	MIGRATE           bool   `env:"MIGRATE"`
	POSTGRES_DSN      string `env:"POSTGRES_DSN"`
	AGENT_BINARY_NAME string `env:"AGENT_BINARY_NAME"`
}

var appConfig *Config

func Load() (*Config, error) {
	if appConfig != nil {
		return appConfig, nil
	}

	cfg, err := env.ParseAs[Config]()
	if err != nil {
		return nil, err
	}

	cfg.POSTGRES_DSN = envOrFile("POSTGRES_DSN", false)
	appConfig = &cfg

	return appConfig, nil
}

func MustLoad() *Config {
	c, err := Load()
	if err != nil {
		panic(err)
	}
	return c
}

func parseArraySecret(key, separator string, required bool) []string {
	secretString := envOrFile(key, required)

	shards := strings.Split(secretString, separator)

	res := make([]string, 0, len(shards))
	for _, v := range shards {
		tr := strings.TrimSpace(v)
		if tr != "" {
			res = append(res, strings.TrimSpace(v))
		}
	}

	return res
}

func envOrFile(key string, required bool) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	if path := os.Getenv(key + "_FILE"); path != "" {
		data, err := os.ReadFile(path)
		if err == nil {
			return strings.TrimSpace(string(data))
		}
	}
	if required {
		panic(key + "(_FILE) not provided")
	}
	return ""
}

// Config хранит конфигурацию приложения
type ConfigBase struct {
	ENV          string `env:"ENV"`
	SERVICE_NAME string `env:"SERVICE_NAME"`
}
