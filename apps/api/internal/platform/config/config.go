// Package config reads the server's settings from the environment.
package config

import "errors"

// Config holds the settings of the server.
type Config struct {
	Addr        string
	DatabaseURL string
}

// Load reads the settings through getenv, normally os.Getenv.
func Load(getenv func(string) string) (Config, error) {
	cfg := Config{Addr: getenv("API_ADDR"), DatabaseURL: getenv("DATABASE_URL")}
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is not set")
	}

	if cfg.Addr == "" {
		cfg.Addr = "127.0.0.1:8080"
	}

	return cfg, nil
}
