package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port              string
	GoogleClientID    string
	GoogleClientSecret string
	GoogleRedirectURL string
	PaystackSecretKey string
	DBPath            string
}

var AppConfig Config

func LoadConfig() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	AppConfig = Config{
		Port:               getEnv("PORT", "8080"),
		GoogleClientID:     getEnv("GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret: getEnv("GOOGLE_CLIENT_SECRET", ""),
		GoogleRedirectURL:  getEnv("GOOGLE_REDIRECT_URL", "http://localhost:8080/auth/google/callback"),
		PaystackSecretKey:  getEnv("PAYSTACK_SECRET_KEY", ""),
		DBPath:             getEnv("DB_PATH", "se7en.db"),
	}

	if AppConfig.GoogleClientID == "" || AppConfig.GoogleClientSecret == "" {
		log.Println("Warning: Google Client ID/Secret not set")
	}
	if AppConfig.PaystackSecretKey == "" {
		log.Println("Warning: Paystack Secret Key not set")
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
