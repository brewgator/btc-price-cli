package providers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	coinbaseBaseURL    = "https://api.coinbase.com/v2"
	coinbaseTimeout    = 30 * time.Second
	coinbaseMaxRetries = 3
	coinbaseRetryDelay = time.Second
)

type CoinbaseProvider struct {
	httpClient *http.Client
}

type CoinbaseAPIError struct {
	StatusCode int
	Message    string
}

// Name returns the provider name
func (c *CoinbaseProvider) Name() string {
	return "Coinbase"
}

func (e *CoinbaseAPIError) Error() string {
	return fmt.Sprintf("Coinbase API error %d: %s", e.StatusCode, e.Message)
}

// IsAvailable checks if the provider has required configuration
func (c *CoinbaseProvider) IsAvailable() bool {
	return true
}

type CoinbasePriceResponse struct {
	Data struct {
		Currency string            `json:"currency"`
		Rates    map[string]string `json:"rates"`
	} `json:"data"`
}

func NewCoinbase() *CoinbaseProvider {
	return &CoinbaseProvider{
		httpClient: &http.Client{Timeout: coinbaseTimeout},
	}
}

func (c *CoinbaseProvider) GetPrice(ctx context.Context, currency string) (float64, error) {
	var lastErr error

	for attempt := 0; attempt <= coinbaseMaxRetries; attempt++ {
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		default:
		}

		price, err := c.makeRequest(ctx, currency)
		if err == nil {
			return price, nil
		}

		lastErr = err

		// Don't retry on certain errors
		if c.isNonRetryableError(err) {
			return 0, err
		}

		// Don't wait after the last attempt
		if attempt < coinbaseMaxRetries {
			select {
			case <-time.After(coinbaseRetryDelay * time.Duration(attempt+1)):
			case <-ctx.Done():
				return 0, ctx.Err()
			}
		}
	}

	return 0, fmt.Errorf("failed after %d retries: %w", coinbaseMaxRetries, lastErr)
}

func (c *CoinbaseProvider) makeRequest(ctx context.Context, currency string) (float64, error) {
	url := fmt.Sprintf("%s/exchange-rates?currency=BTC", coinbaseBaseURL)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return 0, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Add("accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("making request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusTooManyRequests {
		return 0, &CoinbaseAPIError{StatusCode: resp.StatusCode, Message: "rate limit exceeded"}
	}

	if resp.StatusCode >= 400 && resp.StatusCode < 500 {
		body, _ := io.ReadAll(resp.Body)
		return 0, &CoinbaseAPIError{StatusCode: resp.StatusCode, Message: string(body)}
	}

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("API returned status: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, fmt.Errorf("reading response: %w", err)
	}

	var priceData CoinbasePriceResponse
	if err := json.Unmarshal(body, &priceData); err != nil {
		return 0, fmt.Errorf("unmarshaling JSON: %w", err)
	}

	rateStr, exists := priceData.Data.Rates[strings.ToUpper(currency)]
	if !exists {
		return 0, fmt.Errorf("currency %s not found in response", currency)
	}

	price, err := strconv.ParseFloat(rateStr, 64)
	if err != nil {
		return 0, fmt.Errorf("parsing price as float: %w", err)
	}

	return price, nil
}

// isNonRetryableError determines if an error should not be retried
func (c *CoinbaseProvider) isNonRetryableError(err error) bool {
	var apiErr *CoinbaseAPIError
	if errors.As(err, &apiErr) {
		// Don't retry client errors except rate limiting
		return apiErr.StatusCode >= 400 && apiErr.StatusCode < 500 && apiErr.StatusCode != http.StatusTooManyRequests
	}
	return false
}
