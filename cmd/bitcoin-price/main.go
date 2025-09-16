package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/brewgator/btc-cli-tool/internal/config"
	"github.com/brewgator/btc-cli-tool/pkg/providers"
)

func main() {
	curr := flag.String("currency", "usd", "The currency we want to see BTC priced in.")
	timeout := flag.Duration("timeout", 30*time.Second, "Request timeout duration")
	verbose := flag.Bool("verbose", false, "Enable verbose output")
	flag.Parse()

	cfg := config.Load()

	provider := providers.NewCoinGecko(cfg.CoinGeckoAPIKey)

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	price, err := provider.GetPrice(ctx, "bitcoin", *curr)
	if err != nil {
		handleError(err, *verbose)
		os.Exit(1)
	}

	formatAndPrintPrice("Bitcoin", *curr, price)
}

// handleError provides user-friendly error messages
func handleError(err error, verbose bool) {
	var apiErr *providers.CoinGeckoAPIError

	switch {
	case errors.As(err, &apiErr):
		switch apiErr.StatusCode {
		case 429:
			fmt.Fprintf(os.Stderr, "❌ Rate limit exceeded. Please try again later.\n")
		case 401:
			fmt.Fprintf(os.Stderr, "❌ Invalid API key. Please check your COINGECKO_API_KEY.\n")
		case 404:
			fmt.Fprintf(os.Stderr, "❌ Currency not found. Please check the currency code.\n")
		default:
			fmt.Fprintf(os.Stderr, "❌ API error: %s\n", apiErr.Message)
		}
	case errors.Is(err, context.DeadlineExceeded):
		fmt.Fprintf(os.Stderr, "❌ Request timed out. Please try again or increase timeout with --timeout flag.\n")
	case errors.Is(err, context.Canceled):
		fmt.Fprintf(os.Stderr, "❌ Request was canceled.\n")
	default:
		fmt.Fprintf(os.Stderr, "❌ Failed to fetch Bitcoin price: %s\n", err.Error())
	}

	if verbose {
		fmt.Fprintf(os.Stderr, "Debug: %+v\n", err)
	}
}

// formatAndPrintPrice formats and displays the price with proper formatting
func formatAndPrintPrice(coin, currency string, price float64) {
	currencyUpper := strings.ToUpper(currency)

	// Different formatting based on currency
	var symbol string
	var formatted string

	switch currency {
	case "usd":
		symbol = "$"
		formatted = fmt.Sprintf("%.2f", price)
	case "eur":
		symbol = "€"
		formatted = fmt.Sprintf("%.2f", price)
	case "gbp":
		symbol = "£"
		formatted = fmt.Sprintf("%.2f", price)
	case "btc":
		symbol = "₿"
		formatted = fmt.Sprintf("%.8f", price)
	case "eth":
		symbol = "Ξ"
		formatted = fmt.Sprintf("%.6f", price)
	default:
		symbol = ""
		if price >= 1000000 {
			formatted = fmt.Sprintf("%.2fM", price/1000000)
		} else if price >= 1000 {
			formatted = fmt.Sprintf("%.2fK", price/1000)
		} else {
			formatted = fmt.Sprintf("%.2f", price)
		}
	}

	if symbol != "" {
		fmt.Printf("🪙 %s: %s%s %s\n", coin, symbol, addCommas(formatted), currencyUpper)
	} else {
		fmt.Printf("🪙 %s: %s %s\n", coin, addCommas(formatted), currencyUpper)
	}

	// Add timestamp
	fmt.Printf("📅 Updated: %s\n", time.Now().Format("2006-01-02 15:04:05 MST"))
}

// addCommas adds comma separators to numbers
func addCommas(s string) string {
	// Simple implementation for decimal numbers
	parts := strings.Split(s, ".")
	intPart := parts[0]

	// Add commas to integer part
	n := len(intPart)
	if n <= 3 {
		return s
	}

	var result strings.Builder
	for i, digit := range intPart {
		if i > 0 && (n-i)%3 == 0 {
			result.WriteString(",")
		}
		result.WriteRune(digit)
	}

	if len(parts) > 1 {
		result.WriteString(".")
		result.WriteString(parts[1])
	}

	return result.String()
}
