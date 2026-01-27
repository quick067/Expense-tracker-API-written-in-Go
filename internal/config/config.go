package config

import(
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct{
	DBHost string
	DBUser string
	DBPassword string
	DBName string
	DBPort string

	JWTSecret string

	ServerPort string
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system env variables")
	}

	config := Config{
		DBHost: os.Getenv("DB_HOST"),
		DBUser: os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName: os.Getenv("DB_NAME"),
		DBPort: os.Getenv("DB_PORT"),

		JWTSecret: os.Getenv("JWTSECRET"),

		ServerPort: os.Getenv("SERVER_PORT"),
	}

	return &config
}