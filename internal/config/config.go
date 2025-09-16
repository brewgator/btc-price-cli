package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Config holds application configuration
type Config struct {
	APIKey          string // Legacy field for bitcoin-price compatibility
	CoinGeckoAPIKey string
	CoinbaseAPIKey  string
	BinanceAPIKey   string
}

// Load loads configuration from environment variables and .env file
func Load() *Config {
	// Load .env file if it exists (silently ignore if not found)
	_ = godotenv.Load()

	coinGeckoAPIKey := os.Getenv("COINGECKO_API_KEY")
	if coinGeckoAPIKey == "" {
		log.Fatal("COINGECKO_API_KEY environment variable is required")
	}

	return &Config{
		APIKey:          coinGeckoAPIKey, // For backward compatibility with bitcoin-price
		CoinGeckoAPIKey: coinGeckoAPIKey,
		CoinbaseAPIKey:  os.Getenv("COINBASE_API_KEY"),
		BinanceAPIKey:   os.Getenv("BINANCE_API_KEY"),
	}
}
