package coingecko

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
	defaultBaseURL   = "https://api.coingecko.com/api/v3"
	defaultTimeout   = 30 * time.Second
	defaultMaxRetries = 3
	retryDelay       = time.Second
)

// NewClient creates a new CoinGecko API client
func NewClient(apiKey string) *Client {
	return &Client{
		apiKey:     apiKey,
		baseURL:    defaultBaseURL,
		httpClient: &http.Client{Timeout: defaultTimeout},
		maxRetries: defaultMaxRetries,
	}
}

// SetBaseURL allows overriding the base URL (useful for testing)
func (c *Client) SetBaseURL(baseURL string) {
	c.baseURL = baseURL
}

// GetBitcoinPrice fetches the current Bitcoin price in the specified currency with retries
func (c *Client) GetBitcoinPrice(currency string) (float64, error) {
	return c.GetBitcoinPriceWithContext(context.Background(), currency)
}

// GetBitcoinPriceWithContext fetches the current Bitcoin price with context and retries
func (c *Client) GetBitcoinPriceWithContext(ctx context.Context, currency string) (float64, error) {
	return c.GetPriceWithContext(ctx, "bitcoin", currency)
}

// GetPrice fetches the price for any cryptocurrency with retries
func (c *Client) GetPrice(coinID, currency string) (float64, error) {
	return c.GetPriceWithContext(context.Background(), coinID, currency)
}

// GetPriceWithContext fetches the price for any cryptocurrency with context and retries
func (c *Client) GetPriceWithContext(ctx context.Context, coinID, currency string) (float64, error) {
	var lastErr error
	
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		default:
		}
		
		price, err := c.makeRequest(ctx, coinID, currency)
		if err == nil {
			return price, nil
		}
		
		lastErr = err
		
		// Don't retry on certain errors
		if isNonRetryableError(err) {
			return 0, err
		}
		
		// Don't wait after the last attempt
		if attempt < c.maxRetries {
			select {
			case <-time.After(retryDelay * time.Duration(attempt+1)):
			case <-ctx.Done():
				return 0, ctx.Err()
			}
		}
	}
	
	return 0, fmt.Errorf("failed after %d retries: %w", c.maxRetries, lastErr)
}

// makeRequest performs a single API request
func (c *Client) makeRequest(ctx context.Context, coinID, currency string) (float64, error) {
	url := fmt.Sprintf("%s/simple/price?ids=%s&vs_currencies=%s", c.baseURL, coinID, currency)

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
		return 0, &APIError{StatusCode: resp.StatusCode, Message: "rate limit exceeded"}
	}
	
	if resp.StatusCode >= 400 && resp.StatusCode < 500 {
		body, _ := io.ReadAll(resp.Body)
		return 0, &APIError{StatusCode: resp.StatusCode, Message: string(body)}
	}
	
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("API returned status: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, fmt.Errorf("reading response: %w", err)
	}

	var priceData PriceResponse
	if err := json.Unmarshal(body, &priceData); err != nil {
		return 0, fmt.Errorf("unmarshaling JSON: %w", err)
	}

	price, exists := priceData[coinID][currency]
	if !exists {
		return 0, fmt.Errorf("coin %s or currency %s not found in response", coinID, currency)
	}

	return price, nil
}

// isNonRetryableError determines if an error should not be retried
func isNonRetryableError(err error) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		// Don't retry client errors except rate limiting
		return apiErr.StatusCode >= 400 && apiErr.StatusCode < 500 && apiErr.StatusCode != http.StatusTooManyRequests
	}
	return false
}
