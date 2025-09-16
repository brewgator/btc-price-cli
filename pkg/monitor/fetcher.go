package monitor

import (
	"context"
	"fmt"

	"github.com/brewgator/btc-cli-tool/pkg/providers"
)

// Monitor orchestrates fetching prices from multiple providers and calculating consensus
type Monitor struct {
	providers    []providers.PriceProvider
	minProviders int
}

// ConsensusResult contains the consensus price and metadata
type ConsensusResult struct {
	Price    float64
	MinPrice float64
	MaxPrice float64
	StdDev   float64
	Prices   map[string]float64 // provider name -> price
	Errors   map[string]error   // provider name -> error
}

// New creates a new Monitor with the given providers and minimum provider requirement
func New(providerList []providers.PriceProvider, minProviders int) *Monitor {
	return &Monitor{
		providers:    providerList,
		minProviders: minProviders,
	}
}

// GetConsensusPrice fetches prices from all providers and calculates consensus
func (m *Monitor) GetConsensusPrice(ctx context.Context, currency string) (*ConsensusResult, error) {
	// TODO: Implement concurrent fetching and consensus calculation

	// For now, just use the first available provider
	fmt.Print(m.providers)
	for _, provider := range m.providers {
		fmt.Println(provider.Name())

		if !provider.IsAvailable() {
			continue
		}

		price, err := provider.GetPrice(ctx, currency)
		if err != nil {
			continue
		}

		// Return stub result with single provider
		fmt.Println(price)
		// return &ConsensusResult{
		// 	Price:    price,
		// 	MinPrice: price,
		// 	MaxPrice: price,
		// 	StdDev:   0,
		// 	Prices:   map[string]float64{provider.Name(): price},
		// 	Errors:   make(map[string]error),
		// }, nil
	}

	return nil, fmt.Errorf("no providers available or all failed")
}
