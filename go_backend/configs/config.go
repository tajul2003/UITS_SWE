package configs

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// EnvConfig .env
func EnvConfig(key string) string {
	// load .env
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// return key value
	return os.Getenv(key)
}
