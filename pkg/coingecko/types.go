package coingecko

// PriceResponse represents the response from CoinGecko price API
type PriceResponse map[string]map[string]float64

// Client represents a CoinGecko API client
type Client struct {
	apiKey  string
	baseURL string
}
