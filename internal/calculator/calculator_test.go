package calculator

import (
	"testing"
	"time"

	"github.com/goIdioms/grinex-rate-provider/internal/exchange"
)

func TestCalculator_Calculate(t *testing.T) {
	calc := New()
	now := time.Now()

	rates := []exchange.SpotRate{
		{Ask: 100.0, Bid: 99.0, Timestamp: now},
		{Ask: 102.0, Bid: 101.0, Timestamp: now},
		{Ask: 98.0, Bid: 97.0, Timestamp: now},
		{Ask: 105.0, Bid: 104.0, Timestamp: now},
		{Ask: 99.0, Bid: 98.0, Timestamp: now},
	}

	tests := []struct {
		name    string
		rates   []exchange.SpotRate
		method  Method
		n       int
		m       int
		wantAsk float64
		wantBid float64
		wantErr bool
	}{
		{
			name:    "topN - first element",
			rates:   rates,
			method:  MethodTopN,
			n:       1,
			m:       0,
			wantAsk: 98.0,
			wantBid: 97.0,
			wantErr: false,
		},
		{
			name:    "topN - third element",
			rates:   rates,
			method:  MethodTopN,
			n:       3,
			m:       0,
			wantAsk: 100.0,
			wantBid: 99.0,
			wantErr: false,
		},
		{
			name:    "topN - last element",
			rates:   rates,
			method:  MethodTopN,
			n:       5,
			m:       0,
			wantAsk: 105.0,
			wantBid: 104.0,
			wantErr: false,
		},
		{
			name:    "avgNM - average of positions 2-4",
			rates:   rates,
			method:  MethodAvgNM,
			n:       2,
			m:       4,
			wantAsk: 100.33333333333333,
			wantBid: 99.33333333333333,
			wantErr: false,
		},
		{
			name:    "avgNM - average of all",
			rates:   rates,
			method:  MethodAvgNM,
			n:       1,
			m:       5,
			wantAsk: 100.8,
			wantBid: 99.8,
			wantErr: false,
		},
		{
			name:    "empty rates",
			rates:   []exchange.SpotRate{},
			method:  MethodTopN,
			n:       1,
			m:       0,
			wantErr: true,
		},
		{
			name:    "topN - n exceeds available rates",
			rates:   rates,
			method:  MethodTopN,
			n:       10,
			m:       0,
			wantErr: true,
		},
		{
			name:    "topN - n is zero",
			rates:   rates,
			method:  MethodTopN,
			n:       0,
			m:       0,
			wantErr: true,
		},
		{
			name:    "topN - n is negative",
			rates:   rates,
			method:  MethodTopN,
			n:       -1,
			m:       0,
			wantErr: true,
		},
		{
			name:    "avgNM - n > m",
			rates:   rates,
			method:  MethodAvgNM,
			n:       4,
			m:       2,
			wantErr: true,
		},
		{
			name:    "avgNM - m exceeds available rates",
			rates:   rates,
			method:  MethodAvgNM,
			n:       1,
			m:       10,
			wantErr: true,
		},
		{
			name:    "unknown method",
			rates:   rates,
			method:  "unknown",
			n:       1,
			m:       0,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := calc.Calculate(tt.rates, tt.method, tt.n, tt.m)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Calculate() error = nil, wantErr = true")
				}
				return
			}

			if err != nil {
				t.Errorf("Calculate() error = %v, wantErr = false", err)
				return
			}

			if got.Ask != tt.wantAsk {
				t.Errorf("Calculate() ask = %v, want %v", got.Ask, tt.wantAsk)
			}

			if got.Bid != tt.wantBid {
				t.Errorf("Calculate() bid = %v, want %v", got.Bid, tt.wantBid)
			}
		})
	}
}

func TestCalculator_Sorting(t *testing.T) {
	calc := New()
	now := time.Now()

	rates := []exchange.SpotRate{
		{Ask: 105.0, Bid: 104.0, Timestamp: now},
		{Ask: 98.0, Bid: 97.0, Timestamp: now},
		{Ask: 102.0, Bid: 101.0, Timestamp: now},
	}

	result, err := calc.Calculate(rates, MethodTopN, 1, 0)
	if err != nil {
		t.Fatalf("Calculate() error = %v", err)
	}

	if result.Ask != 98.0 {
		t.Errorf("Calculate() should return sorted result, got ask = %v, want 98.0", result.Ask)
	}
}
