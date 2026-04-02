package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/trace"
)

type Rate struct {
	ID        int64
	Ask       float64
	Bid       float64
	CreatedAt time.Time
}

type Repository interface {
	SaveRate(ctx context.Context, ask, bid float64, timestamp time.Time) error
	GetLatestRate(ctx context.Context) (*Rate, error)
	Close() error
}

type PostgresRepository struct {
	db     *sql.DB
	tracer trace.Tracer
}

func NewPostgresRepository(dsn string, maxConns, minConns int, maxLifetime time.Duration) (*PostgresRepository, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	db.SetMaxOpenConns(maxConns)
	db.SetMaxIdleConns(minConns)
	db.SetConnMaxLifetime(maxLifetime)

	return &PostgresRepository{
		db:     db,
		tracer: otel.Tracer("repository.postgres"),
	}, nil
}

func (r *PostgresRepository) SaveRate(ctx context.Context, ask, bid float64, timestamp time.Time) error {
	ctx, span := r.tracer.Start(ctx, "PostgresRepository.SaveRate")
	defer span.End()

	_, err := r.db.ExecContext(ctx,
		`INSERT INTO rates (ask, bid, created_at) VALUES ($1, $2, $3)`,
		ask, bid, timestamp,
	)
	if err != nil {
		return fmt.Errorf("failed to save rate: %w", err)
	}

	return nil
}

func (r *PostgresRepository) GetLatestRate(ctx context.Context) (*Rate, error) {
	ctx, span := r.tracer.Start(ctx, "PostgresRepository.GetLatestRate")
	defer span.End()

	var rate Rate
	err := r.db.QueryRowContext(ctx,
		`SELECT id, ask, bid, created_at FROM rates ORDER BY created_at DESC LIMIT 1`,
	).Scan(&rate.ID, &rate.Ask, &rate.Bid, &rate.CreatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get latest rate: %w", err)
	}

	return &rate, nil
}

func (r *PostgresRepository) Close() error {
	return r.db.Close()
}
