package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

type Metrics struct {
	GetRatesRequestsTotal *prometheus.CounterVec
	ExchangeRequestsTotal *prometheus.CounterVec
	GetRatesDuration      *prometheus.HistogramVec
	ExchangeDuration      prometheus.Histogram
	CurrentAskPrice       prometheus.Gauge
	CurrentBidPrice       prometheus.Gauge
	ExchangeErrorsTotal   prometheus.Counter
	StorageErrorsTotal    prometheus.Counter
}

func New() *Metrics {
	return &Metrics{
		GetRatesRequestsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "get_rates_requests_total",
				Help: "Total number of GetRates requests",
			},
			[]string{"method"},
		),
		ExchangeRequestsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "exchange_requests_total",
				Help: "Total number of exchange API requests",
			},
			[]string{"status"},
		),
		GetRatesDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "get_rates_duration_seconds",
				Help:    "Duration of GetRates requests",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"method"},
		),
		ExchangeDuration: promauto.NewHistogram(
			prometheus.HistogramOpts{
				Name:    "exchange_request_duration_seconds",
				Help:    "Duration of exchange API requests",
				Buckets: prometheus.DefBuckets,
			},
		),
		CurrentAskPrice: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "current_ask_price",
				Help: "Current ask price from exchange",
			},
		),
		CurrentBidPrice: promauto.NewGauge(
			prometheus.GaugeOpts{
				Name: "current_bid_price",
				Help: "Current bid price from exchange",
			},
		),
		ExchangeErrorsTotal: promauto.NewCounter(
			prometheus.CounterOpts{
				Name: "exchange_errors_total",
				Help: "Total number of exchange API errors",
			},
		),
		StorageErrorsTotal: promauto.NewCounter(
			prometheus.CounterOpts{
				Name: "storage_errors_total",
				Help: "Total number of storage errors",
			},
		),
	}
}

func (m *Metrics) RecordGetRatesRequest(method string, duration float64) {
	m.GetRatesRequestsTotal.WithLabelValues(method).Inc()
	m.GetRatesDuration.WithLabelValues(method).Observe(duration)
}

func (m *Metrics) RecordExchangeRequest(status string, duration float64) {
	m.ExchangeRequestsTotal.WithLabelValues(status).Inc()
	m.ExchangeDuration.Observe(duration)
}

func (m *Metrics) UpdateCurrentPrices(ask, bid float64) {
	m.CurrentAskPrice.Set(ask)
	m.CurrentBidPrice.Set(bid)
}

func (m *Metrics) RecordExchangeError() {
	m.ExchangeErrorsTotal.Inc()
}

func (m *Metrics) RecordStorageError() {
	m.StorageErrorsTotal.Inc()
}
