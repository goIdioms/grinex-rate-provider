package config

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	GRPCPort          string
	DBHost            string
	DBPort            string
	DBUser            string
	DBPassword        string
	DBName            string
	DBSSLMode         string
	DBMaxConns        int
	DBMinConns        int
	DBMaxLifetime     time.Duration
	ExchangeURL       string
	ExchangeMarket    string
	ExchangeAPIKey    string
	RequestTimeout    time.Duration
	ExchangeRetries   int
	ExchangeRetryWait time.Duration
	OTELEndpoint      string
	OTELEnabled       bool
	PrometheusPort    string
	MetricsEnabled    bool
	LogLevel          string
	ServiceName       string
	ServiceVersion    string
	ShutdownTimeout   time.Duration
}

func Load() *Config {
	cfg := &Config{}

	flag.StringVar(&cfg.GRPCPort, "grpc-port", mustEnv("GRPC_PORT"), "")
	flag.StringVar(&cfg.DBHost, "db-host", mustEnv("DB_HOST"), "")
	flag.StringVar(&cfg.DBPort, "db-port", mustEnv("DB_PORT"), "")
	flag.StringVar(&cfg.DBUser, "db-user", mustEnv("DB_USER"), "")
	flag.StringVar(&cfg.DBPassword, "db-password", mustEnv("DB_PASSWORD"), "")
	flag.StringVar(&cfg.DBName, "db-name", mustEnv("DB_NAME"), "")
	flag.StringVar(&cfg.DBSSLMode, "db-sslmode", mustEnv("DB_SSLMODE"), "")
	flag.StringVar(&cfg.ExchangeURL, "exchange-url", mustEnv("EXCHANGE_URL"), "")
	flag.StringVar(&cfg.ExchangeMarket, "exchange-market", mustEnv("EXCHANGE_MARKET"), "")
	flag.StringVar(&cfg.ExchangeAPIKey, "exchange-api-key", os.Getenv("EXCHANGE_API_KEY"), "")
	flag.StringVar(&cfg.OTELEndpoint, "otel-endpoint", mustEnv("OTEL_ENDPOINT"), "")
	flag.StringVar(&cfg.PrometheusPort, "prometheus-port", mustEnv("PROMETHEUS_PORT"), "")
	flag.StringVar(&cfg.LogLevel, "log-level", mustEnv("LOG_LEVEL"), "")
	flag.StringVar(&cfg.ServiceName, "service-name", mustEnv("SERVICE_NAME"), "")
	flag.StringVar(&cfg.ServiceVersion, "service-version", mustEnv("SERVICE_VERSION"), "")

	flag.BoolVar(&cfg.OTELEnabled, "otel-enabled", mustEnvBool("OTEL_ENABLED"), "")
	flag.BoolVar(&cfg.MetricsEnabled, "metrics-enabled", mustEnvBool("METRICS_ENABLED"), "")

	flag.IntVar(&cfg.DBMaxConns, "db-max-conns", mustEnvInt("DB_MAX_CONNS"), "")
	flag.IntVar(&cfg.DBMinConns, "db-min-conns", mustEnvInt("DB_MIN_CONNS"), "")
	flag.IntVar(&cfg.ExchangeRetries, "exchange-retries", mustEnvInt("EXCHANGE_RETRIES"), "")

	cfg.DBMaxLifetime = mustEnvDuration("DB_MAX_LIFETIME")
	cfg.RequestTimeout = mustEnvDuration("REQUEST_TIMEOUT")
	cfg.ExchangeRetryWait = mustEnvDuration("EXCHANGE_RETRY_WAIT")
	cfg.ShutdownTimeout = mustEnvDuration("SHUTDOWN_TIMEOUT")

	flag.Parse()

	return cfg
}

func (c *Config) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.DBHost, c.DBPort, c.DBUser, c.DBPassword, c.DBName, c.DBSSLMode,
	)
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic(fmt.Sprintf("environment variable %s is required", key))
	}
	return v
}

func mustEnvBool(key string) bool {
	v := mustEnv(key)
	b, err := strconv.ParseBool(v)
	if err != nil {
		panic(fmt.Sprintf("invalid bool value for %s: %s", key, v))
	}
	return b
}

func mustEnvInt(key string) int {
	v := mustEnv(key)
	i, err := strconv.Atoi(v)
	if err != nil {
		panic(fmt.Sprintf("invalid int value for %s: %s", key, v))
	}
	return i
}

func mustEnvDuration(key string) time.Duration {
	v := mustEnv(key)
	d, err := time.ParseDuration(v)
	if err != nil {
		panic(fmt.Sprintf("invalid duration value for %s: %s", key, v))
	}
	return d
}
