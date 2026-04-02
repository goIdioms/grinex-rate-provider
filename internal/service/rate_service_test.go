package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.uber.org/zap"

	"github.com/goIdioms/grinex-rate-provider/internal/exchange"
	"github.com/goIdioms/grinex-rate-provider/internal/repository"
	pb "github.com/goIdioms/grinex-rate-provider/pkg/proto"
)

type mockExchangeClient struct {
	rates []exchange.SpotRate
	err   error
}

func (m *mockExchangeClient) GetSpotRates(_ context.Context) ([]exchange.SpotRate, error) {
	return m.rates, m.err
}

type mockRepository struct {
	savedAsk   float64
	savedBid   float64
	savedTime  time.Time
	saveErr    error
	latestRate *repository.Rate
	getErr     error
}

func (m *mockRepository) SaveRate(_ context.Context, ask, bid float64, timestamp time.Time) error {
	m.savedAsk = ask
	m.savedBid = bid
	m.savedTime = timestamp
	return m.saveErr
}

func (m *mockRepository) GetLatestRate(_ context.Context) (*repository.Rate, error) {
	return m.latestRate, m.getErr
}

func (m *mockRepository) Close() error {
	return nil
}

func TestRateService_GetRates(t *testing.T) {
	now := time.Now()
	testRates := []exchange.SpotRate{
		{Ask: 100.0, Bid: 99.0, Timestamp: now},
		{Ask: 102.0, Bid: 101.0, Timestamp: now},
		{Ask: 98.0, Bid: 97.0, Timestamp: now},
	}

	tests := []struct {
		name       string
		exchange   *mockExchangeClient
		repository *mockRepository
		req        *pb.GetRatesRequest
		wantAsk    float64
		wantBid    float64
		wantErr    bool
	}{
		{
			name: "successful topN request",
			exchange: &mockExchangeClient{
				rates: testRates,
			},
			repository: &mockRepository{},
			req: &pb.GetRatesRequest{
				Method: "topN",
				N:      1,
			},
			wantAsk: 98.0,
			wantBid: 97.0,
			wantErr: false,
		},
		{
			name: "successful avgNM request",
			exchange: &mockExchangeClient{
				rates: testRates,
			},
			repository: &mockRepository{},
			req: &pb.GetRatesRequest{
				Method: "avgNM",
				N:      1,
				M:      2,
			},
			wantAsk: 99.0,
			wantBid: 98.0,
			wantErr: false,
		},
		{
			name: "default method (topN)",
			exchange: &mockExchangeClient{
				rates: testRates,
			},
			repository: &mockRepository{},
			req: &pb.GetRatesRequest{
				N: 2,
			},
			wantAsk: 100.0,
			wantBid: 99.0,
			wantErr: false,
		},
		{
			name: "exchange error",
			exchange: &mockExchangeClient{
				err: errors.New("exchange error"),
			},
			repository: &mockRepository{},
			req: &pb.GetRatesRequest{
				Method: "topN",
				N:      1,
			},
			wantErr: true,
		},
		{
			name: "repository error",
			exchange: &mockExchangeClient{
				rates: testRates,
			},
			repository: &mockRepository{
				saveErr: errors.New("repository error"),
			},
			req: &pb.GetRatesRequest{
				Method: "topN",
				N:      1,
			},
			wantErr: true,
		},
		{
			name: "invalid calculation parameters",
			exchange: &mockExchangeClient{
				rates: testRates,
			},
			repository: &mockRepository{},
			req: &pb.GetRatesRequest{
				Method: "topN",
				N:      10,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger, _ := zap.NewDevelopment()
			svc := NewRateService(tt.exchange, tt.repository, nil, logger)

			resp, err := svc.GetRates(context.Background(), tt.req)

			if tt.wantErr {
				if err == nil {
					t.Errorf("GetRates() error = nil, wantErr = true")
				}
				return
			}

			if err != nil {
				t.Errorf("GetRates() error = %v, wantErr = false", err)
				return
			}

			if resp.Ask != tt.wantAsk {
				t.Errorf("GetRates() ask = %v, want %v", resp.Ask, tt.wantAsk)
			}

			if resp.Bid != tt.wantBid {
				t.Errorf("GetRates() bid = %v, want %v", resp.Bid, tt.wantBid)
			}

			if resp.Timestamp == nil {
				t.Errorf("GetRates() timestamp is nil")
			}

			if tt.repository.savedAsk != tt.wantAsk {
				t.Errorf("Repository.SaveRate() ask = %v, want %v", tt.repository.savedAsk, tt.wantAsk)
			}

			if tt.repository.savedBid != tt.wantBid {
				t.Errorf("Repository.SaveRate() bid = %v, want %v", tt.repository.savedBid, tt.wantBid)
			}
		})
	}
}

func TestRateService_HealthCheck(t *testing.T) {
	tests := []struct {
		name       string
		exchange   *mockExchangeClient
		repository *mockRepository
		want       bool
	}{
		{
			name: "healthy",
			exchange: &mockExchangeClient{
				rates: []exchange.SpotRate{
					{Ask: 100.0, Bid: 99.0, Timestamp: time.Now()},
				},
			},
			repository: &mockRepository{
				latestRate: &repository.Rate{
					ID:        1,
					Ask:       100.0,
					Bid:       99.0,
					CreatedAt: time.Now(),
				},
			},
			want: true,
		},
		{
			name: "exchange unavailable",
			exchange: &mockExchangeClient{
				err: errors.New("exchange error"),
			},
			repository: &mockRepository{},
			want:       false,
		},
		{
			name: "database unavailable",
			exchange: &mockExchangeClient{
				rates: []exchange.SpotRate{
					{Ask: 100.0, Bid: 99.0, Timestamp: time.Now()},
				},
			},
			repository: &mockRepository{
				getErr: errors.New("db error"),
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger, _ := zap.NewDevelopment()
			svc := NewRateService(tt.exchange, tt.repository, nil, logger)

			resp, err := svc.HealthCheck(context.Background(), &pb.HealthCheckRequest{})

			if err != nil {
				t.Errorf("HealthCheck() error = %v", err)
				return
			}

			if resp.Healthy != tt.want {
				t.Errorf("HealthCheck() healthy = %v, want %v", resp.Healthy, tt.want)
			}
		})
	}
}
