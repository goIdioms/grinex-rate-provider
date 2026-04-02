package exchange

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestGrinexClient_GetSpotRates(t *testing.T) {
	tests := []struct {
		name       string
		response   string
		statusCode int
		wantErr    bool
		wantLen    int
	}{
		{
			name: "successful response",
			response: `{
				"asks": [
					{"price": "100.50", "quantity": "10.0"},
					{"price": "101.00", "quantity": "5.0"},
					{"price": "101.50", "quantity": "3.0"}
				],
				"bids": [
					{"price": "100.00", "quantity": "8.0"},
					{"price": "99.50", "quantity": "6.0"},
					{"price": "99.00", "quantity": "4.0"}
				]
			}`,
			statusCode: http.StatusOK,
			wantErr:    false,
			wantLen:    3,
		},
		{
			name: "empty order book",
			response: `{
				"asks": [],
				"bids": []
			}`,
			statusCode: http.StatusOK,
			wantErr:    true,
			wantLen:    0,
		},
		{
			name:       "server error",
			response:   `{"error": "internal server error"}`,
			statusCode: http.StatusInternalServerError,
			wantErr:    true,
			wantLen:    0,
		},
		{
			name:       "invalid json",
			response:   `{invalid json}`,
			statusCode: http.StatusOK,
			wantErr:    true,
			wantLen:    0,
		},
		{
			name: "different array lengths",
			response: `{
				"asks": [
					{"price": "100.50", "quantity": "10.0"}
				],
				"bids": [
					{"price": "100.00", "quantity": "8.0"},
					{"price": "99.50", "quantity": "6.0"}
				]
			}`,
			statusCode: http.StatusOK,
			wantErr:    false,
			wantLen:    1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Get("market") != "usdtrub" {
					t.Errorf("expected market=usdtrub, got %s", r.URL.Query().Get("market"))
				}
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.statusCode)
				w.Write([]byte(tt.response))
			}))
			defer server.Close()

			client := NewGrinexClient(server.URL, "usdtrub", 5*time.Second, 1, 100*time.Millisecond)
			rates, err := client.GetSpotRates(context.Background())

			if tt.wantErr {
				if err == nil {
					t.Errorf("GetSpotRates() error = nil, wantErr = true")
				}
				return
			}

			if err != nil {
				t.Errorf("GetSpotRates() error = %v, wantErr = false", err)
				return
			}

			if len(rates) != tt.wantLen {
				t.Errorf("GetSpotRates() returned %d rates, want %d", len(rates), tt.wantLen)
			}

			for _, rate := range rates {
				if rate.Ask <= 0 {
					t.Errorf("GetSpotRates() ask = %v, want > 0", rate.Ask)
				}
				if rate.Bid <= 0 {
					t.Errorf("GetSpotRates() bid = %v, want > 0", rate.Bid)
				}
				if rate.Timestamp.IsZero() {
					t.Errorf("GetSpotRates() timestamp is zero")
				}
			}
		})
	}
}

func TestGrinexClient_NetworkError(t *testing.T) {
	client := NewGrinexClient("http://localhost:1", "usdtrub", 1*time.Second, 1, 100*time.Millisecond)
	_, err := client.GetSpotRates(context.Background())
	if err == nil {
		t.Errorf("GetSpotRates() expected network error, got nil")
	}
}

func TestGrinexClient_ContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"asks": [], "bids": []}`))
	}))
	defer server.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	client := NewGrinexClient(server.URL, "usdtrub", 5*time.Second, 1, 100*time.Millisecond)
	_, err := client.GetSpotRates(ctx)
	if err == nil {
		t.Errorf("GetSpotRates() expected context error, got nil")
	}
}
