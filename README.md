# USDT Rate Service

gRPC service for fetching USDT/RUB rates from Grinex exchange with PostgreSQL storage.

**Repository:** https://github.com/goIdioms/grinex-rate-provider

## Quick Start

```bash
cp .env.example .env
make docker-up
```

## Run

```bash
# Docker (all services)
make docker-up

# Locally
make build && make run
```

## API

| Method | Description |
|--------|-------------|
| `GetRates` | Get USDT rate |
| `HealthCheck` | Health check |

### GetRates

```bash
grpcurl -plaintext localhost:50051 rates.RateService.GetRates
```

```protobuf
// Request
message GetRatesRequest {
  string method = 1;  // "topN" | "avgNM"
  int32 n = 2;       // position or start of range
  int32 m = 3;       // end of range (for avgNM)
}

// Response
message GetRatesResponse {
  double ask = 1;
  double bid = 2;
  google.protobuf.Timestamp timestamp = 3;
}
```

## Monitoring

| Service | URL |
|---------|-----|
| Prometheus (metrics) | http://localhost:9090/metrics |
| Jaeger (traces) | http://localhost:16686 |

## Configuration

Environment variables in `.env`:

| Variable | Description | Default |
|----------|-------------|---------|
| `GRPC_PORT` | gRPC port | 50051 |
| `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME` | PostgreSQL | — |
| `EXCHANGE_URL` | Grinex API URL | https://grinex.io/api/v1/spot |
| `EXCHANGE_MARKET` | Trading pair | usdta7a5 |
| `OTEL_ENABLED` | Enable traces | true |
| `OTEL_ENDPOINT` | Jaeger endpoint | jaeger:4317 |

## Commands

```bash
make build        # Build
make test         # Tests
make docker-up    # Start stack
make docker-down  # Stop
make lint         # Linting
```
