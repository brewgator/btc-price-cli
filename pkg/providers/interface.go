package providers

import "context"

// PriceProvider defines the interface that all price providers must implement
type PriceProvider interface {
	// GetPrice fetches the price for a given coin in the specified currency
	GetPrice(ctx context.Context, currency string) (float64, error)

	// Name returns the human-readable name of this provider
	Name() string

	// IsAvailable checks if the provider is properly configured and available
	IsAvailable() bool
}
