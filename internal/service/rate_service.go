package service

import (
	"context"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	timestamppb "google.golang.org/protobuf/types/known/timestamppb"

	"github.com/goIdioms/grinex-rate-provider/internal/calculator"
	"github.com/goIdioms/grinex-rate-provider/internal/exchange"
	"github.com/goIdioms/grinex-rate-provider/internal/metrics"
	"github.com/goIdioms/grinex-rate-provider/internal/repository"
	pb "github.com/goIdioms/grinex-rate-provider/pkg/proto"
)

type RateService struct {
	pb.UnimplementedRateServiceServer
	exchange   exchange.Client
	repository repository.Repository
	calc       *calculator.Calculator
	metrics    *metrics.Metrics
	logger     *zap.Logger
	tracer     trace.Tracer
}

func NewRateService(
	exchange exchange.Client,
	repo repository.Repository,
	m *metrics.Metrics,
	logger *zap.Logger,
) *RateService {
	return &RateService{
		exchange:   exchange,
		repository: repo,
		calc:       calculator.New(),
		metrics:    m,
		logger:     logger,
		tracer:     otel.Tracer("service.rate"),
	}
}

func (s *RateService) recordMetrics(fn func(m *metrics.Metrics)) {
	if s.metrics != nil {
		fn(s.metrics)
	}
}

func (s *RateService) GetRates(ctx context.Context, req *pb.GetRatesRequest) (*pb.GetRatesResponse, error) {
	ctx, span := s.tracer.Start(ctx, "RateService.GetRates")
	defer span.End()

	start := time.Now()
	method := req.GetMethod()
	if method == "" {
		method = "topN"
	}

	s.logger.Info("GetRates called",
		zap.String("method", method),
		zap.Int32("n", req.GetN()),
		zap.Int32("m", req.GetM()),
	)

	fetchStart := time.Now()
	rates, err := s.exchange.GetSpotRates(ctx)
	fetchDuration := time.Since(fetchStart).Seconds()

	if err != nil {
		s.logger.Error("failed to fetch rates from exchange", zap.Error(err))
		s.recordMetrics(func(m *metrics.Metrics) {
			m.RecordExchangeError()
			m.RecordExchangeRequest("error", fetchDuration)
		})
		return nil, status.Errorf(codes.Internal, "failed to fetch rates: %v", err)
	}

	s.recordMetrics(func(m *metrics.Metrics) {
		m.RecordExchangeRequest("success", fetchDuration)
	})

	calcMethod := calculator.Method(method)
	n := int(req.GetN())
	m := int(req.GetM())

	if n <= 0 {
		n = 1
	}
	if m <= 0 {
		m = n
	}

	rate, err := s.calc.Calculate(rates, calcMethod, n, m)
	if err != nil {
		s.logger.Error("failed to calculate rates", zap.Error(err))
		return nil, status.Errorf(codes.InvalidArgument, "failed to calculate rates: %v", err)
	}

	if err := s.repository.SaveRate(ctx, rate.Ask, rate.Bid, rate.Timestamp); err != nil {
		s.logger.Error("failed to save rate to database", zap.Error(err))
		s.recordMetrics(func(m *metrics.Metrics) {
			m.RecordStorageError()
		})
		return nil, status.Errorf(codes.Internal, "failed to save rate: %v", err)
	}

	s.recordMetrics(func(m *metrics.Metrics) {
		m.RecordGetRatesRequest(method, time.Since(start).Seconds())
		m.UpdateCurrentPrices(rate.Ask, rate.Bid)
	})

	s.logger.Info("GetRates completed",
		zap.Float64("ask", rate.Ask),
		zap.Float64("bid", rate.Bid),
	)

	return &pb.GetRatesResponse{
		Ask:       rate.Ask,
		Bid:       rate.Bid,
		Timestamp: timestamppb.New(rate.Timestamp),
	}, nil
}

func (s *RateService) HealthCheck(ctx context.Context, _ *pb.HealthCheckRequest) (*pb.HealthCheckResponse, error) {
	ctx, span := s.tracer.Start(ctx, "RateService.HealthCheck")
	defer span.End()

	_, err := s.exchange.GetSpotRates(ctx)
	if err != nil {
		s.logger.Warn("health check: exchange unavailable", zap.Error(err))
		return &pb.HealthCheckResponse{
			Healthy: false,
			Status:  "exchange unavailable",
		}, nil
	}

	_, err = s.repository.GetLatestRate(ctx)
	if err != nil {
		s.logger.Warn("health check: database unavailable", zap.Error(err))
		return &pb.HealthCheckResponse{
			Healthy: false,
			Status:  "database unavailable",
		}, nil
	}

	return &pb.HealthCheckResponse{
		Healthy: true,
		Status:  "healthy",
	}, nil
}
