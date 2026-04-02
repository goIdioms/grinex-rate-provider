package calculator

import (
	"fmt"
	"sort"

	"github.com/goIdioms/grinex-rate-provider/internal/exchange"
)

type Method string

const (
	MethodTopN  Method = "topN"
	MethodAvgNM Method = "avgNM"
)

type Calculator struct{}

func New() *Calculator {
	return &Calculator{}
}

func (c *Calculator) Calculate(rates []exchange.SpotRate, method Method, n, m int) (*exchange.SpotRate, error) {
	if len(rates) == 0 {
		return nil, fmt.Errorf("no rates provided")
	}

	sorted := make([]exchange.SpotRate, len(rates))
	copy(sorted, rates)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Ask < sorted[j].Ask
	})

	switch method {
	case MethodTopN:
		return c.topN(sorted, n)
	case MethodAvgNM:
		return c.avgNM(sorted, n, m)
	default:
		return nil, fmt.Errorf("unknown method: %s", method)
	}
}

func (c *Calculator) topN(rates []exchange.SpotRate, n int) (*exchange.SpotRate, error) {
	if n <= 0 {
		return nil, fmt.Errorf("n must be positive")
	}
	if n > len(rates) {
		return nil, fmt.Errorf("n (%d) exceeds available rates (%d)", n, len(rates))
	}

	rate := rates[n-1]
	return &rate, nil
}

func (c *Calculator) avgNM(rates []exchange.SpotRate, n, m int) (*exchange.SpotRate, error) {
	if n <= 0 || m <= 0 {
		return nil, fmt.Errorf("n and m must be positive")
	}
	if n > m {
		return nil, fmt.Errorf("n (%d) must be less than or equal to m (%d)", n, m)
	}
	if m > len(rates) {
		return nil, fmt.Errorf("m (%d) exceeds available rates (%d)", m, len(rates))
	}

	var totalAsk, totalBid float64
	count := m - n + 1

	for i := n - 1; i < m; i++ {
		totalAsk += rates[i].Ask
		totalBid += rates[i].Bid
	}

	return &exchange.SpotRate{
		Ask:       totalAsk / float64(count),
		Bid:       totalBid / float64(count),
		Timestamp: rates[n-1].Timestamp,
	}, nil
}
