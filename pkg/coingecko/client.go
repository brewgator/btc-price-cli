package coingecko

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const defaultBaseURL = "https://api.coingecko.com/api/v3"

// NewClient creates a new CoinGecko API client
func NewClient(apiKey string) *Client {
	return &Client{
		apiKey:     apiKey,
		baseURL:    defaultBaseURL,
		httpClient: &http.Client{},
	}
}

// SetBaseURL allows overriding the base URL (useful for testing)
func (c *Client) SetBaseURL(baseURL string) {
	c.baseURL = baseURL
}

// GetBitcoinPrice fetches the current Bitcoin price in the specified currency
func (c *Client) GetBitcoinPrice(currency string) (float64, error) {
	url := fmt.Sprintf("%s/simple/price?ids=bitcoin&vs_currencies=%s", c.baseURL, currency)

	req, err := http.NewRequest("GET", url, nil)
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

	btcPrice, exists := priceData["bitcoin"][currency]
	if !exists {
		return 0, fmt.Errorf("currency %s not found in response", currency)
	}

	return btcPrice, nil
}

// GetPrice fetches the price for any cryptocurrency
func (c *Client) GetPrice(coinID, currency string) (float64, error) {
	url := fmt.Sprintf("%s/simple/price?ids=%s&vs_currencies=%s", c.baseURL, coinID, currency)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return 0, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Add("accept", "application/json")
	req.Header.Add("x-cg-demo-api-key", c.apiKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("making request: %w", err)
	}
	defer resp.Body.Close()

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
