package coingecko

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetBitcoinPrice_WithTestServer(t *testing.T) {
	tests := []struct {
		name          string
		currency      string
		responseBody  string
		statusCode    int
		expectedPrice float64
		expectedError bool
	}{
		{
			name:          "successful USD request",
			currency:      "usd",
			responseBody:  `{"bitcoin":{"usd":45000.50}}`,
			statusCode:    http.StatusOK,
			expectedPrice: 45000.50,
			expectedError: false,
		},
		{
			name:          "successful EUR request",
			currency:      "eur",
			responseBody:  `{"bitcoin":{"eur":42000.75}}`,
			statusCode:    http.StatusOK,
			expectedPrice: 42000.75,
			expectedError: false,
		},
		{
			name:          "currency not found",
			currency:      "xyz",
			responseBody:  `{"bitcoin":{"usd":45000.50}}`,
			statusCode:    http.StatusOK,
			expectedPrice: 0,
			expectedError: true,
		},
		{
			name:          "API error response",
			currency:      "usd",
			responseBody:  `{"error":"rate limit exceeded"}`,
			statusCode:    http.StatusTooManyRequests,
			expectedPrice: 0,
			expectedError: true,
		},
		{
			name:          "invalid JSON response",
			currency:      "usd",
			responseBody:  `invalid json`,
			statusCode:    http.StatusOK,
			expectedPrice: 0,
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a test server
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// Verify the request
				if r.URL.Path != "/simple/price" {
					t.Errorf("Expected path /simple/price, got %s", r.URL.Path)
				}

				expectedQuery := fmt.Sprintf("ids=bitcoin&vs_currencies=%s", tt.currency)
				if r.URL.RawQuery != expectedQuery {
					t.Errorf("Expected query %s, got %s", expectedQuery, r.URL.RawQuery)
				}

				// Check headers
				if r.Header.Get("accept") != "application/json" {
					t.Error("Expected accept header to be application/json")
				}

				if r.Header.Get("x-cg-demo-api-key") == "" {
					t.Error("Expected API key header to be present")
				}

				// Send response
				w.WriteHeader(tt.statusCode)
				w.Write([]byte(tt.responseBody))
			}))
			defer server.Close()

			// Create client and set test server URL
			client := NewClient("test-api-key")
			client.SetBaseURL(server.URL)

			// Execute test
			price, err := client.GetBitcoinPrice(tt.currency)

			// Verify results
			if tt.expectedError {
				if err == nil {
					t.Error("Expected an error, but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error, but got: %v", err)
				}
				if price != tt.expectedPrice {
					t.Errorf("Expected price %f, got %f", tt.expectedPrice, price)
				}
			}
		})
	}
}

// Benchmark test
func BenchmarkGetBitcoinPrice(b *testing.B) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"bitcoin":{"usd":45000.50}}`))
	}))
	defer server.Close()

	client := NewClient("test-api-key")
	client.SetBaseURL(server.URL)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := client.GetBitcoinPrice("usd")
		if err != nil {
			b.Fatal(err)
		}
	}
}
