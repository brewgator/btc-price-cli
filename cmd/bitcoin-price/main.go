package main

import (
	"flag"
	"fmt"
	"log"
	"strings"

	"github.com/brewgator/bitcoin-price/internal/config"
	"github.com/brewgator/bitcoin-price/pkg/coingecko"
)

func main() {
	curr := flag.String("currency", "usd", "The currency we want to see BTC priced in.")
	flag.Parse()

	cfg := config.Load()

	client := coingecko.NewClient(cfg.APIKey)

	price, err := client.GetBitcoinPrice(*curr)
	if err != nil {
		log.Fatalf("Error fetching Bitcoin price: %v", err)
	}

	fmt.Printf("Bitcoin price in %s: %.2f\n", strings.ToUpper(*curr), price)
}
