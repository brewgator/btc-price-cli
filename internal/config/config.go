package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Config holds application configuration
type Config struct {
	APIKey string
}

// Load loads configuration from environment variables and .env file
func Load() *Config {
	// Load .env file if it exists (silently ignore if not found)
	_ = godotenv.Load()

	apiKey := os.Getenv("COINGECKO_API_KEY")
	if apiKey == "" {
		log.Fatal("COINGECKO_API_KEY environment variable is required")
	}

	return &Config{
		APIKey: apiKey,
	}
}
