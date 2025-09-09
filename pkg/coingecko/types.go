package coingecko

import (
	"fmt"
	"net/http"
)

// PriceResponse represents the response from CoinGecko price API
type PriceResponse map[string]map[string]float64

// HTTPClient interface allows for easy mocking
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

// APIError represents an error from the CoinGecko API
type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API error %d: %s", e.StatusCode, e.Message)
}

// Client represents a CoinGecko API client
type Client struct {
	apiKey     string
	baseURL    string
	httpClient HTTPClient
	maxRetries int
}
