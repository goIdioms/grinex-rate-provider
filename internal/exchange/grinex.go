package exchange

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-resty/resty/v2"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

type SpotRate struct {
	Ask       float64   `json:"ask"`
	Bid       float64   `json:"bid"`
	Timestamp time.Time `json:"timestamp"`
}

type OrderBookEntry struct {
	Price    float64 `json:"price,string"`
	Volume   float64 `json:"volume,string"`
	Quantity float64 `json:"quantity,string"`
}

type OrderBookResponse struct {
	Asks      []OrderBookEntry `json:"asks"`
	Bids      []OrderBookEntry `json:"bids"`
	Timestamp int64            `json:"timestamp"`
}

type Client interface {
	GetSpotRates(ctx context.Context) ([]SpotRate, error)
}

type GrinexClient struct {
	client *resty.Client
	tracer trace.Tracer
	url    string
	market string
}

func NewGrinexClient(url, market string, timeout time.Duration, retries int, retryWait time.Duration) *GrinexClient {
	client := resty.New().
		SetTimeout(timeout).
		SetRetryCount(retries).
		SetRetryWaitTime(retryWait).
		SetRetryMaxWaitTime(5 * time.Second)

	return &GrinexClient{
		client: client,
		tracer: otel.Tracer("exchange.grinex"),
		url:    url,
		market: market,
	}
}

func (g *GrinexClient) GetSpotRates(ctx context.Context) ([]SpotRate, error) {
	ctx, span := g.tracer.Start(ctx, "GrinexClient.GetSpotRates")
	defer span.End()

	var orderBook OrderBookResponse

	resp, err := g.client.R().
		SetContext(ctx).
		SetQueryParam("symbol", g.market).
		SetResult(&OrderBookResponse{}).
		Get(g.url + "/depth")

	if err != nil {
		return nil, fmt.Errorf("failed to fetch order book: %w", err)
	}

	if resp.StatusCode() != 200 {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode())
	}

	if err := json.Unmarshal(resp.Body(), &orderBook); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	rates := make([]SpotRate, 0, len(orderBook.Asks))
	timestamp := time.Unix(orderBook.Timestamp, 0)

	for i := 0; i < len(orderBook.Asks) && i < len(orderBook.Bids); i++ {
		rates = append(rates, SpotRate{
			Ask:       orderBook.Asks[i].Price,
			Bid:       orderBook.Bids[i].Price,
			Timestamp: timestamp,
		})
	}

	if len(rates) == 0 {
		return nil, fmt.Errorf("no rates available")
	}

	return rates, nil
}
