package api

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/neurorune/trypost-go/internal/domain"
)

type contextKey string

const tokenKey contextKey = "api_token"

func tokenFrom(ctx context.Context) *domain.APIToken {
	tok, _ := ctx.Value(tokenKey).(*domain.APIToken)
	return tok
}

// authenticate resolves the bearer token once for the whole API subtree.
func (s *Server) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			writeAPIError(w, http.StatusUnauthorized, "unauthorized", "missing bearer token", "")
			return
		}
		plaintext := strings.TrimSpace(strings.TrimPrefix(header, "Bearer "))
		token, err := s.tokens.Resolve(r.Context(), plaintext)
		if err != nil {
			writeAPIError(w, http.StatusUnauthorized, "unauthorized", "invalid or expired token", "")
			return
		}
		s.touchToken(token.ID)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), tokenKey, token)))
	})
}

// touchToken records last use at most once a minute per token, so a busy
// agent does not issue one UPDATE per request or spawn a goroutine per call.
func (s *Server) touchToken(id string) {
	now := s.now()
	s.touchMu.Lock()
	if last, ok := s.lastTouch[id]; ok && now.Sub(last) < time.Minute {
		s.touchMu.Unlock()
		return
	}
	s.lastTouch[id] = now
	s.touchMu.Unlock()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		s.tokens.Touch(ctx, id)
	}()
}

// auth checks the scope and injects the workspace path.
func (s *Server) auth(scope string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := tokenFrom(r.Context())
		if token == nil {
			writeAPIError(w, http.StatusUnauthorized, "unauthorized", "missing token", "")
			return
		}
		if !token.HasScope(scope) {
			writeAPIError(w, http.StatusForbidden, "forbidden", "token lacks scope "+scope, "")
			return
		}
		next(w, r)
	}
}

func (s *Server) recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				s.log.Error("panic serving request", "panic", rec, "path", r.URL.Path)
				writeAPIError(w, http.StatusInternalServerError, "internal_error", "internal server error", "")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (s *Server) requestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		requestID := r.Header.Get("X-Request-Id")
		if requestID == "" {
			requestID = uuid.NewString()
		}
		w.Header().Set("X-Request-Id", requestID)
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		s.log.Info("http",
			"method", r.Method,
			"path", r.URL.Path,
			"status", sw.status,
			"duration_ms", time.Since(start).Milliseconds(),
			"request_id", requestID,
		)
	})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 4<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return domain.Invalid("body", "invalid JSON: "+err.Error())
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

type apiErrorBody struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
		Field   string `json:"field,omitempty"`
	} `json:"error"`
}

func writeAPIError(w http.ResponseWriter, status int, code, message, field string) {
	var body apiErrorBody
	body.Error.Code = code
	body.Error.Message = message
	body.Error.Field = field
	writeJSON(w, status, body)
}

// writeError is the single place mapping domain errors to HTTP.
func writeError(w http.ResponseWriter, log *slog.Logger, err error) {
	var validation *domain.ValidationError
	switch {
	case errors.As(err, &validation):
		writeAPIError(w, http.StatusUnprocessableEntity, "validation_error", validation.Message, validation.Field)
	case errors.Is(err, domain.ErrNotFound):
		writeAPIError(w, http.StatusNotFound, "not_found", "resource not found", "")
	case errors.Is(err, domain.ErrConflict):
		writeAPIError(w, http.StatusConflict, "conflict", "the resource is in a state that does not allow this operation", "")
	case errors.Is(err, domain.ErrUnauthorized):
		writeAPIError(w, http.StatusUnauthorized, "unauthorized", "unauthorized", "")
	case errors.Is(err, domain.ErrForbidden):
		writeAPIError(w, http.StatusForbidden, "forbidden", "forbidden", "")
	default:
		log.Error("request failed", "error", err)
		writeAPIError(w, http.StatusInternalServerError, "internal_error", "internal server error", "")
	}
}
