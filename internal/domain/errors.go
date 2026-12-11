package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	ErrNotFound     = errors.New("not found")
	ErrConflict     = errors.New("conflict")
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden    = errors.New("forbidden")
)

// ValidationError describes a rejected request in a way that can be returned
// to an API client field by field.
type ValidationError struct {
	Field   string `json:"field,omitempty"`
	Message string `json:"message"`
}

func (e *ValidationError) Error() string {
	if e.Field == "" {
		return e.Message
	}
	return e.Field + ": " + e.Message
}

// Invalid builds a ValidationError.
func Invalid(field, message string) error {
	return &ValidationError{Field: field, Message: message}
}

// ErrorCategory classifies publisher failures so the worker knows whether a
// retry can help and the UI can show an actionable message.
type ErrorCategory string

const (
	CategoryAuth        ErrorCategory = "auth"
	CategoryPermission  ErrorCategory = "permission"
	CategoryRateLimit   ErrorCategory = "rate_limit"
	CategoryServer      ErrorCategory = "server_error"
	CategoryContent     ErrorCategory = "content_policy"
	CategoryMedia       ErrorCategory = "media"
	CategoryUnsupported ErrorCategory = "unsupported"
	CategoryUnknown     ErrorCategory = "unknown"
)

// PublishError is returned by a Publisher. Retryable is explicit because
// guessing from an HTTP status at the worker is how posts get duplicated.
type PublishError struct {
	Category   ErrorCategory
	Message    string
	Retryable  bool
	RetryAfter time.Duration
	Status     int
	Cause      error
}

func (e *PublishError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	if e.Cause != nil {
		return e.Cause.Error()
	}
	return "publish failed"
}

func (e *PublishError) Unwrap() error { return e.Cause }

// PublishResult is what a successful publisher returns.
type PublishResult struct {
	PlatformPostID string
	URL            string
	Meta           map[string]any
}

// ValidateContent enforces the per-platform text and media limits. It counts
// Unicode code points, not bytes, matching the original application's use of
// mb_strlen.
func ValidateContent(p Platform, content string, media []Media) error {
	spec := p.Spec()
	if !p.Valid() {
		return Invalid("platform", "unknown platform "+string(p))
	}
	if utf8.RuneCountInString(content) > spec.MaxContentLength {
		return Invalid("content", fmt.Sprintf("%s allows at most %d characters", spec.Label, spec.MaxContentLength))
	}
	if spec.RequiresContent && strings.TrimSpace(content) == "" {
		return Invalid("content", spec.Label+" requires text content")
	}
	if strings.TrimSpace(content) == "" && len(media) == 0 {
		return Invalid("content", "a post needs text or media")
	}
	if spec.MaxImages > 0 && len(media) > spec.MaxImages {
		return Invalid("media", fmt.Sprintf("%s allows at most %d media items", spec.Label, spec.MaxImages))
	}
	for i, item := range media {
		if strings.TrimSpace(item.URL) == "" {
			return Invalid(fmt.Sprintf("media[%d].url", i), "media URL is required")
		}
		if !strings.HasPrefix(item.URL, "https://") && !strings.HasPrefix(item.URL, "http://") {
			return Invalid(fmt.Sprintf("media[%d].url", i), "media URL must be absolute")
		}
	}
	return nil
}
