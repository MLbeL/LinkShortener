package configs

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Db   DbConfig
	Auth AuthConfig
}

type DbConfig struct {
	Host     string
	User     string
	Password string
	NameDb   string
	Port     string
	SSLmode  string
}

type AuthConfig struct {
	Secret string
}

func LoadConfig() *Config {
	err := godotenv.Load(".env")
	if err != nil {
		log.Println("error loading .env file, using default config")
	}
	return &Config{
		Db: DbConfig{
			Host:     os.Getenv("DB_HOST"),
			User:     os.Getenv("DB_USER"),
			Password: os.Getenv("DB_PASSWORD"),
			NameDb:   os.Getenv("DB_NAME"),
			Port:     os.Getenv("DB_PORT"),
			SSLmode:  os.Getenv("DB_SSLMODE"),
		},
		Auth: AuthConfig{
			os.Getenv("SECRET"),
		},
	}
}
