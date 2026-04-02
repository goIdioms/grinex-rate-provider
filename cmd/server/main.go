package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"

	"github.com/goIdioms/grinex-rate-provider/internal/config"
	"github.com/goIdioms/grinex-rate-provider/internal/exchange"
	"github.com/goIdioms/grinex-rate-provider/internal/logger"
	"github.com/goIdioms/grinex-rate-provider/internal/metrics"
	"github.com/goIdioms/grinex-rate-provider/internal/repository"
	"github.com/goIdioms/grinex-rate-provider/internal/server"
	"github.com/goIdioms/grinex-rate-provider/internal/tracer"
)

func main() {
	cfg := config.Load()

	log, err := logger.New(cfg.LogLevel)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to init logger: %v\n", err)
		os.Exit(1)
	}
	defer log.Sync()

	if cfg.OTELEnabled {
		tp, err := tracer.Init(cfg.OTELEndpoint, cfg.ServiceName, cfg.ServiceVersion)
		if err != nil {
			log.Fatal("failed to init tracer", zap.Error(err))
		}
		defer func() {
			ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
			defer cancel()
			if err := tp.Shutdown(ctx); err != nil {
				log.Error("tracer shutdown error", zap.Error(err))
			}
		}()
	}

	repo, err := repository.NewPostgresRepository(
		cfg.DSN(),
		cfg.DBMaxConns,
		cfg.DBMinConns,
		cfg.DBMaxLifetime,
	)
	if err != nil {
		log.Fatal("failed to init repository", zap.Error(err))
	}
	defer repo.Close()

	exchangeClient := exchange.NewGrinexClient(
		cfg.ExchangeURL,
		cfg.ExchangeMarket,
		cfg.RequestTimeout,
		cfg.ExchangeRetries,
		cfg.ExchangeRetryWait,
	)

	m := metrics.New()
	srv := server.New(cfg, repo, exchangeClient, m, log)

	go func() {
		if err := srv.Run(); err != nil {
			log.Fatal("server error", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down...")
	srv.Shutdown()
	log.Info("server stopped")
}
