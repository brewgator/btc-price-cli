package providers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	coinGeckoBaseURL    = "https://api.coingecko.com/api/v3"
	coinGeckoTimeout    = 30 * time.Second
	coinGeckoMaxRetries = 3
	coinGeckoRetryDelay = time.Second
)

// CoinGeckoProvider implements PriceProvider for CoinGecko API
type CoinGeckoProvider struct {
	apiKey     string
	httpClient *http.Client
}

// CoinGeckoAPIError represents an error from the CoinGecko API
type CoinGeckoAPIError struct {
	StatusCode int
	Message    string
}

func (e *CoinGeckoAPIError) Error() string {
	return fmt.Sprintf("CoinGecko API error %d: %s", e.StatusCode, e.Message)
}

// CoinGeckoPriceResponse represents the response from CoinGecko price API
type CoinGeckoPriceResponse map[string]map[string]float64

// NewCoinGecko creates a new CoinGecko provider
func NewCoinGecko(apiKey string) *CoinGeckoProvider {
	return &CoinGeckoProvider{
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: coinGeckoTimeout},
	}
}

// GetPrice fetches the price with retry logic
func (c *CoinGeckoProvider) GetPrice(ctx context.Context, currency string) (float64, error) {
	var lastErr error

	for attempt := 0; attempt <= coinGeckoMaxRetries; attempt++ {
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
		if attempt < coinGeckoMaxRetries {
			select {
			case <-time.After(coinGeckoRetryDelay * time.Duration(attempt+1)):
			case <-ctx.Done():
				return 0, ctx.Err()
			}
		}
	}

	return 0, fmt.Errorf("failed after %d retries: %w", coinGeckoMaxRetries, lastErr)
}

// makeRequest performs a single API request
func (c *CoinGeckoProvider) makeRequest(ctx context.Context, currency string) (float64, error) {
	url := fmt.Sprintf("%s/simple/price?ids=bitcoin&vs_currencies=%s", coinGeckoBaseURL, currency)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return 0, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Add("accept", "application/json")
	req.Header.Add("x-cg-demo-api-key", c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("making request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusTooManyRequests {
		return 0, &CoinGeckoAPIError{StatusCode: resp.StatusCode, Message: "rate limit exceeded"}
	}

	if resp.StatusCode >= 400 && resp.StatusCode < 500 {
		body, _ := io.ReadAll(resp.Body)
		return 0, &CoinGeckoAPIError{StatusCode: resp.StatusCode, Message: string(body)}
	}

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("API returned status: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, fmt.Errorf("reading response: %w", err)
	}

	var priceData CoinGeckoPriceResponse
	if err := json.Unmarshal(body, &priceData); err != nil {
		return 0, fmt.Errorf("unmarshaling JSON: %w", err)
	}

	price, exists := priceData["bitcoin"][currency]
	if !exists {
		return 0, fmt.Errorf("bitcoin or currency %s not found in response", currency)
	}

	return price, nil
}

// isNonRetryableError determines if an error should not be retried
func (c *CoinGeckoProvider) isNonRetryableError(err error) bool {
	var apiErr *CoinGeckoAPIError
	if errors.As(err, &apiErr) {
		// Don't retry client errors except rate limiting
		return apiErr.StatusCode >= 400 && apiErr.StatusCode < 500 && apiErr.StatusCode != http.StatusTooManyRequests
	}
	return false
}

// Name returns the provider name
func (c *CoinGeckoProvider) Name() string {
	return "CoinGecko"
}

// IsAvailable checks if the provider has required configuration
func (c *CoinGeckoProvider) IsAvailable() bool {
	return c.apiKey != ""
}
