// Package config reads the server's settings from the environment.
package config

import (
	"fmt"

	"github.com/buidangkhoa05/dseller/apps/api/internal/platform/storage"
)

const defaultAddr = "127.0.0.1:8080"

// Config holds the settings of the server.
type Config struct {
	Addr        string
	DatabaseURL string
	Storage     storage.Settings
}

// Load reads the settings through getenv, normally os.Getenv.
func Load(getenv func(string) string) (Config, error) {
	cfg := Config{Addr: getenv("API_ADDR")}
	if cfg.Addr == "" {
		cfg.Addr = defaultAddr
	}

	var secretKey string

	required := []struct {
		name   string
		target *string
	}{
		{"DATABASE_URL", &cfg.DatabaseURL},
		{"S3_ENDPOINT", &cfg.Storage.Endpoint},
		{"S3_REGION", &cfg.Storage.Region},
		{"S3_BUCKET", &cfg.Storage.Bucket},
		{"S3_ACCESS_KEY", &cfg.Storage.AccessKey},
		{"S3_SECRET_KEY", &secretKey},
	}

	for _, setting := range required {
		*setting.target = getenv(setting.name)
		if *setting.target == "" {
			return Config{}, fmt.Errorf("%s is not set", setting.name)
		}
	}

	cfg.Storage.SecretKey = storage.NewSecret(secretKey)

	return cfg, nil
}
