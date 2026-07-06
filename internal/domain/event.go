package domain

import (
	"fmt"
	"net/url"
	"time"

	"github.com/gasonger0/go-webhooks/internal/ingestor/repository"
)

type WebhookStatus string

// Status constants
const (
	StatusPending    WebhookStatus = "pending"    // Created, waits for delivery
	StatusProcessing WebhookStatus = "processing" // Handled for processing
	StatusSent       WebhookStatus = "sent"       // Sent successfuly
	StatusFailed     WebhookStatus = "failed"     // Finite error
	StatusRetrying   WebhookStatus = "retrying"   // Temporary error, will retry
)

type WebhookEvent struct {
	ID          string
	URL         string
	Headers     []byte
	Payload     []byte
	MaxAttempts int
	Timeout     time.Duration
	Status      WebhookStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// Validates WH entity with rules of business-domain
func (e *WebhookEvent) Validate() error {
	if e.ID == "" {
		return fmt.Errorf(ErrEmptyEventID)
	}

	if e.URL == "" {
		return fmt.Errorf(ErrEmptyUrl)
	}

	if parsed, err := url.ParseRequestURI(e.URL); err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return fmt.Errorf(ErrInvalidUrl, err)
	}

	if len(e.Payload) == 0 {
		return fmt.Errorf(ErrEmptyPayload)
	}

	return nil
}

// Checks if event reached it's finite status
func (e *WebhookEvent) IsTerminal() bool {
	return e.Status == StatusSent || e.Status == StatusFailed
}

// Checks possibility of retry
func (e *WebhookEvent) CanRetry(attemptRate int) bool {
	return attemptRate < e.MaxAttempts && e.Status != StatusSent
}

func NewWebhookEvent(id, url string, payload, headers []byte, maxAttempts int, timeout time.Duration) *WebhookEvent {
	if maxAttempts <= 0 {
		maxAttempts = 3 // TODO to env config
	}

	if timeout <= 0 {
		timeout = 5 * time.Second
	}

	now := time.Now().UTC()
	return &WebhookEvent{
		ID:          id,
		URL:         url,
		Headers:     headers,
		Payload:     payload,
		MaxAttempts: maxAttempts,
		Timeout:     timeout,
		Status:      StatusPending,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

func ToDomain(ev repository.WebhookEvent) *WebhookEvent {
	return &WebhookEvent{
		ID:          ev.ID.String(),
		URL:         ev.Url,
		Payload:     ev.Payload,
		Headers:     ev.Headers,
		MaxAttempts: int(ev.MaxAttempts),
		Timeout:     time.Duration(ev.Timeout),
		CreatedAt:   ev.CreatedAt,
		UpdatedAt:   ev.UpdatedAt,
	}
}
