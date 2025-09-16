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
	"github.com/brewgator/btc-cli-tool/pkg/monitor"
	"github.com/brewgator/btc-cli-tool/pkg/providers"
)

func main() {
	curr := flag.String("currency", "usd", "The currency we want to see BTC priced in.")
	timeout := flag.Duration("timeout", 30*time.Second, "Request timeout duration")
	verbose := flag.Bool("verbose", false, "Enable verbose output")
	minProviders := flag.Int("min-providers", 2, "Minimum successful providers for consensus")
	flag.Parse()

	cfg := config.Load()

	// Initialize all configured providers
	providerList := []providers.PriceProvider{
		providers.NewCoinGecko(cfg.CoinGeckoAPIKey),
		providers.NewCoinbase(),
		// providers.NewBinance(), // No API key needed for public endpoints
	}

	// Create monitor with providers
	btcMonitor := monitor.New(providerList, *minProviders)

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	// Fetch consensus price
	result, err := btcMonitor.GetConsensusPrice(ctx, *curr)
	if err != nil {
		handleError(err, *verbose)
		os.Exit(1)
	}

	// Display results
	formatAndPrintConsensus(result, *curr, *verbose)
}

func handleError(err error, verbose bool) {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		fmt.Fprintf(os.Stderr, "❌ Request timed out. Please try again or increase timeout with --timeout flag.\n")
	case errors.Is(err, context.Canceled):
		fmt.Fprintf(os.Stderr, "❌ Request was canceled.\n")
	default:
		fmt.Fprintf(os.Stderr, "❌ Failed to fetch Bitcoin consensus price: %s\n", err.Error())
	}

	if verbose {
		fmt.Fprintf(os.Stderr, "Debug: %+v\n", err)
	}
}

func formatAndPrintConsensus(result *monitor.ConsensusResult, currency string, verbose bool) {
	// Reuse existing formatAndPrintPrice but show consensus info
	formatAndPrintPrice("Bitcoin (Consensus)", currency, result.Price)

	if verbose {
		fmt.Printf("📊 Consensus Details:\n")
		fmt.Printf("   Providers used: %d/%d\n", len(result.Prices), len(result.Prices)+len(result.Errors))
		fmt.Printf("   Price range: $%.2f - $%.2f\n", result.MinPrice, result.MaxPrice)
		fmt.Printf("   Standard deviation: $%.2f\n", result.StdDev)

		for provider, price := range result.Prices {
			fmt.Printf("   %s: $%.2f\n", provider, price)
		}

		if len(result.Errors) > 0 {
			fmt.Printf("⚠️  Failed providers:\n")
			for provider, err := range result.Errors {
				fmt.Printf("   %s: %v\n", provider, err)
			}
		}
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
