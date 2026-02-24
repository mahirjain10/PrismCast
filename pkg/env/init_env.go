package envs

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
)

func Load() (string, error) {
	processEnv, ok := os.LookupEnv("PRISM_CAST_ENV")
	if !ok || strings.TrimSpace(processEnv) == "" {
		processEnv = "local"
	}
	processEnv = strings.ToLower(strings.TrimSpace(processEnv))

	wd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("get working dir: %w", err)
	}

	var envFile string
	switch processEnv {
	case "local":
		envFile = filepath.Join(wd, ".env.local")
	case "development":
		envFile = filepath.Join(wd, ".env.development")
	case "production":
		return processEnv, nil
	default:
		return "", fmt.Errorf("invalid PRISM_CAST_ENV %q (use local|development|production)", processEnv)
	}

	if err := godotenv.Load(envFile); err != nil {
		if os.IsNotExist(err) {
			return processEnv, nil
		}
		return "", fmt.Errorf("load %s: %w", envFile, err)
	}

	return processEnv, nil
}

func MustGetEnv(key string) (string, error) {
	value, ok := os.LookupEnv(key)
	if !ok || strings.TrimSpace(value) == "" {
		return "", fmt.Errorf("missing required env var: %s", key)
	}
	return value, nil
}
