package service

import (
	"context"
	"time"

	"github.com/gasonger0/go-webhooks/internal/domain"
	"github.com/gasonger0/go-webhooks/internal/ingestor/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Isolating layer by using this instead of repository.CreateEventsParams (DI principle)
type IngestRequest struct {
	Url         string        `json:"url"`
	Payload     []byte        `json:"payload"`
	Headers     []byte        `json:"headers"`
	MaxAttempts int           `json:"max_attempts"`
	Timeout     time.Duration `json:"timeout"`
}

type IngestResponse struct {
	ID     string `json:"id"`
	Status string `json:"status"`
	Err    string `json:"err,omitempty"`
}

type Service interface {
	Ingest(ctx context.Context, req IngestRequest) (*domain.WebhookEvent, error)
}
type service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) Service {
	return &service{pool: pool}
}

func (s *service) Ingest(ctx context.Context, req IngestRequest) (*domain.WebhookEvent, error) {
	event := domain.NewWebhookEvent(
		uuid.NewString(),
		req.Url,
		req.Payload,
		req.Headers,
		int(req.MaxAttempts),
		time.Duration(req.Timeout),
	)

	if err := event.Validate(); err != nil {
		return nil, err
	}

	tx, err := s.pool.Begin(ctx)
	defer tx.Rollback(ctx)

	if err != nil {
		return nil, err
	}

	q := repository.New(tx)
	params := repository.CreateEventParams{
		ID:          uuid.MustParse(event.ID),
		Url:         event.URL,
		Headers:     []byte(event.Headers),
		Payload:     event.Payload,
		MaxAttempts: int32(event.MaxAttempts),
		Timeout:     event.Timeout.Milliseconds(),
		Status:      string(event.Status),
	}

	dbEvent, err := q.CreateEvent(ctx, params)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return domain.ToDomain(dbEvent), nil
}
