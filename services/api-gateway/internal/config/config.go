package config

import (
	"log"

	envs "github.com/mahirjain10/PrismCast/pkg/env"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	JwtSecret  string
	AppPort    string
}

// Read only struct
func LoadEnv() Config {
	if envFile, err := envs.Load(); err == nil {
		log.Printf("env file %s loaded", envFile)
	} else {
		log.Println("error while loading env: ", err)
	}
	mustHaveEnvs := []string{"DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME", "JWT_SECRET", "APP_PORT"}

	config := new(Config)
	for _, env := range mustHaveEnvs {
		value, err := envs.MustGetEnv(env)
		if err != nil {
			// if doesnt have value then panic
			panic(err)
		}
		log.Printf("value %s of env %s", env, value)
		switch env {
		case "DB_HOST":
			config.DBHost = value
		case "DB_PORT":
			config.DBPort = value
		case "DB_USER":
			config.DBUser = value
		case "DB_PASSWORD":
			config.DBPassword = value
		case "JWT_SECRET":
			config.JwtSecret = value
		case "DB_NAME":
			config.DBName = value
		case "APP_PORT":
			config.AppPort = value
			log.Printf("app port %s", config.AppPort)

		default:
			log.Printf("%s env case unhandled", env)
		}
	}

	return *config
}
