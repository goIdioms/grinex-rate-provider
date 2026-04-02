package server

import (
	"context"
	"net"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	"github.com/goIdioms/grinex-rate-provider/internal/config"
	"github.com/goIdioms/grinex-rate-provider/internal/exchange"
	"github.com/goIdioms/grinex-rate-provider/internal/metrics"
	"github.com/goIdioms/grinex-rate-provider/internal/repository"
	"github.com/goIdioms/grinex-rate-provider/internal/service"
	pb "github.com/goIdioms/grinex-rate-provider/pkg/proto"
)

type Server struct {
	grpcServer    *grpc.Server
	metricsServer *http.Server
	cfg           *config.Config
	logger        *zap.Logger
}

func New(cfg *config.Config, repo repository.Repository, exchangeClient *exchange.GrinexClient, m *metrics.Metrics, logger *zap.Logger) *Server {
	rateSvc := service.NewRateService(exchangeClient, repo, m, logger)

	grpcServer := grpc.NewServer()
	pb.RegisterRateServiceServer(grpcServer, rateSvc)

	healthServer := health.NewServer()
	healthpb.RegisterHealthServer(grpcServer, healthServer)
	healthServer.SetServingStatus("RateService", healthpb.HealthCheckResponse_SERVING)

	reflection.Register(grpcServer)

	var metricsServer *http.Server
	if cfg.MetricsEnabled {
		mux := http.NewServeMux()
		mux.Handle("/metrics", promhttp.Handler())
		metricsServer = &http.Server{
			Addr:    ":" + cfg.PrometheusPort,
			Handler: mux,
		}
	}

	return &Server{
		grpcServer:    grpcServer,
		metricsServer: metricsServer,
		cfg:           cfg,
		logger:        logger,
	}
}

func (s *Server) Run() error {
	if s.metricsServer != nil {
		go func() {
			s.logger.Info("starting metrics server", zap.String("port", s.cfg.PrometheusPort))
			if err := s.metricsServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				s.logger.Error("metrics server error", zap.Error(err))
			}
		}()
	}

	listener, err := net.Listen("tcp", ":"+s.cfg.GRPCPort)
	if err != nil {
		return err
	}

	s.logger.Info("starting GRPC server", zap.String("port", s.cfg.GRPCPort))
	return s.grpcServer.Serve(listener)
}

func (s *Server) Shutdown() {
	if s.metricsServer != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := s.metricsServer.Shutdown(ctx); err != nil {
			s.logger.Error("metrics server shutdown error", zap.Error(err))
		}
	}
	s.grpcServer.GracefulStop()
}
