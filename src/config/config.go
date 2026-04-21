package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBUrl string
}

func LoadEnv() {
	err := godotenv.Load("./src/.env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}
}

func GetEnv(key string) string {
	name := os.Getenv(key)
	if name == "" {
		log.Fatal("Environment variable " + key + " is not set")
	}
	return name
}
