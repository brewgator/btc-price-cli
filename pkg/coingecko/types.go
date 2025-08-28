package coingecko

import "net/http"

// PriceResponse represents the response from CoinGecko price API
type PriceResponse map[string]map[string]float64

// HTTPClient interface allows for easy mocking
type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

// Client represents a CoinGecko API client
type Client struct {
	apiKey     string
	baseURL    string
	httpClient HTTPClient
}
