package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct{
	DBUrl string
	Port string
}


func Load() Config{
	godotenv.Load()
	return Config{
		DBUrl: os.Getenv("DATABASE_URL"),
		Port: os.Getenv("PORT"),
	}
}