package config

import (
	"log"
	"os"
	"strconv"
)

type Config struct {
	DBUsername string
	DBPassword string
	DBHost     string
	DBPort     int
	DBName     string
}

func NewConfig() *Config {
	cfg := Config{}
	cfg.DBUsername = os.Getenv("DB_USERNAME")
	cfg.DBPassword = os.Getenv("DB_PASSWORD")
	cfg.DBHost = os.Getenv("DB_HOST")
	cfg.DBPort = cfg.getEnvInt("DB_PORT")
	cfg.DBName = os.Getenv("DB_NAME")
	return &cfg
}

func (cfg *Config) getEnvInt(key string) int {
	port, err := strconv.Atoi(os.Getenv(key))
	if err != nil {
		log.Printf("Invalid %s environment variable, %s set to 5432\n", key, key)
		port = 5432
	}
	return port
}
