package app

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"
	"time"
)

const (
	sessionCookie = "trypost-session"
	csrfCookie    = "XSRF-TOKEN"
)

// Session is the server-side state behind the session cookie. It mirrors the
// pieces of Laravel's session the Inertia protocol relies on: the authenticated
// user, the CSRF token, flashed input errors and one-shot flash messages.
type Session struct {
	ID       string
	UserID   string
	CSRF     string
	Flash    map[string]any
	Errors   map[string]string
	Remember bool

	MastodonInstance     string
	MastodonClientID     string
	MastodonClientSecret string
	MastodonState        string
	ConnectReturnTo      string
	ConnectReconnect     string
	LoginRedirect        string
	FacebookState        string
	InstagramFBState     string
	InstagramState       string

	dirty bool
}

type sessionPayload struct {
	UserID   string            `json:"user_id,omitempty"`
	CSRF     string            `json:"csrf"`
	Flash    map[string]any    `json:"flash,omitempty"`
	Errors   map[string]string `json:"errors,omitempty"`
	Remember bool              `json:"remember,omitempty"`

	MastodonInstance     string `json:"mastodon_instance,omitempty"`
	MastodonClientID     string `json:"mastodon_client_id,omitempty"`
	MastodonClientSecret string `json:"mastodon_client_secret,omitempty"`
	MastodonState        string `json:"mastodon_state,omitempty"`
	ConnectReturnTo      string `json:"connect_return_to,omitempty"`
	ConnectReconnect     string `json:"connect_reconnect,omitempty"`
	LoginRedirect        string `json:"login_redirect,omitempty"`
	FacebookState        string `json:"facebook_state,omitempty"`
	InstagramFBState     string `json:"instagram_facebook_state,omitempty"`
	InstagramState       string `json:"instagram_state,omitempty"`
}

// rememberTTL approximates Laravel's remember-me cookie lifetime.
const rememberTTL = 5 * 365 * 24 * time.Hour

func newToken() string {
	var b [24]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic("crypto/rand: " + err.Error())
	}
	return hex.EncodeToString(b[:])
}

func (s *Server) loadSession(ctx context.Context, r *http.Request) *Session {
	if c, err := r.Cookie(sessionCookie); err == nil && c.Value != "" {
		var payload string
		var userID sql.NullString
		var lastActivity int64
		err := s.db.QueryRow(ctx,
			`SELECT payload, user_id, last_activity FROM sessions WHERE id = ?`, c.Value).
			Scan(&payload, &userID, &lastActivity)
		if err == nil {
			var p sessionPayload
			if json.Unmarshal([]byte(payload), &p) == nil {
				ttl := s.cfg.SessionTTL
				if p.Remember {
					ttl = rememberTTL
				}
				if time.Since(time.Unix(lastActivity, 0)) < ttl {
					sess := &Session{
						ID:       c.Value,
						UserID:   p.UserID,
						CSRF:     p.CSRF,
						Flash:    p.Flash,
						Errors:   p.Errors,
						Remember: p.Remember,

						MastodonInstance:     p.MastodonInstance,
						MastodonClientID:     p.MastodonClientID,
						MastodonClientSecret: p.MastodonClientSecret,
						MastodonState:        p.MastodonState,
						ConnectReturnTo:      p.ConnectReturnTo,
						ConnectReconnect:     p.ConnectReconnect,
						LoginRedirect:        p.LoginRedirect,
						FacebookState:        p.FacebookState,
						InstagramFBState:     p.InstagramFBState,
						InstagramState:       p.InstagramState,
					}
					if userID.Valid {
						sess.UserID = userID.String
					}
					if sess.CSRF == "" {
						sess.CSRF = newToken()
						sess.dirty = true
					}
					return sess
				}
			}
		}
	}

	return &Session{
		ID:    newToken(),
		CSRF:  newToken(),
		Flash: map[string]any{},
		dirty: true,
	}
}

func (s *Server) saveSession(ctx context.Context, r *http.Request, sess *Session) error {
	if sess == nil {
		return nil
	}
	payload, err := json.Marshal(sessionPayload{
		UserID:   sess.UserID,
		CSRF:     sess.CSRF,
		Flash:    sess.Flash,
		Errors:   sess.Errors,
		Remember: sess.Remember,

		MastodonInstance:     sess.MastodonInstance,
		MastodonClientID:     sess.MastodonClientID,
		MastodonClientSecret: sess.MastodonClientSecret,
		MastodonState:        sess.MastodonState,
		ConnectReturnTo:      sess.ConnectReturnTo,
		ConnectReconnect:     sess.ConnectReconnect,
		LoginRedirect:        sess.LoginRedirect,
		FacebookState:        sess.FacebookState,
		InstagramFBState:     sess.InstagramFBState,
		InstagramState:       sess.InstagramState,
	})
	if err != nil {
		return err
	}
	now := time.Now().Unix()
	var userID any
	if sess.UserID != "" {
		userID = sess.UserID
	}
	ip := clientIP(r)
	ua := r.UserAgent()

	var execErr error
	switch s.db.Dialect {
	case "postgres":
		_, execErr = s.db.Exec(ctx,
			`INSERT INTO sessions (id, user_id, ip_address, user_agent, payload, last_activity)
			 VALUES (?, ?, ?, ?, ?, ?)
			 ON CONFLICT (id) DO UPDATE SET user_id = EXCLUDED.user_id, ip_address = EXCLUDED.ip_address,
			 user_agent = EXCLUDED.user_agent, payload = EXCLUDED.payload, last_activity = EXCLUDED.last_activity`,
			sess.ID, userID, ip, ua, string(payload), now)
	case "mariadb":
		_, execErr = s.db.Exec(ctx,
			`INSERT INTO sessions (id, user_id, ip_address, user_agent, payload, last_activity)
			 VALUES (?, ?, ?, ?, ?, ?)
			 ON DUPLICATE KEY UPDATE user_id = VALUES(user_id), ip_address = VALUES(ip_address),
			 user_agent = VALUES(user_agent), payload = VALUES(payload), last_activity = VALUES(last_activity)`,
			sess.ID, userID, ip, ua, string(payload), now)
	default:
		_, execErr = s.db.Exec(ctx,
			`INSERT INTO sessions (id, user_id, ip_address, user_agent, payload, last_activity)
			 VALUES (?, ?, ?, ?, ?, ?)
			 ON CONFLICT (id) DO UPDATE SET user_id = excluded.user_id, ip_address = excluded.ip_address,
			 user_agent = excluded.user_agent, payload = excluded.payload, last_activity = excluded.last_activity`,
			sess.ID, userID, ip, ua, string(payload), now)
	}
	return execErr
}

func (s *Server) destroySession(ctx context.Context, sess *Session) {
	if sess == nil {
		return
	}
	_, _ = s.db.Exec(ctx, `DELETE FROM sessions WHERE id = ?`, sess.ID)
}

// regenerate gives an authenticated session a new identifier and CSRF token,
// preventing session fixation across the privilege change.
func (s *Server) regenerateSession(ctx context.Context, sess *Session) {
	old := sess.ID
	sess.ID = newToken()
	sess.CSRF = newToken()
	sess.dirty = true
	if old != "" {
		_, _ = s.db.Exec(ctx, `DELETE FROM sessions WHERE id = ?`, old)
	}
}

func (s *Server) setSessionCookies(w http.ResponseWriter, sess *Session) {
	secure := s.cfg.SecureCookies
	ttl := s.cfg.SessionTTL
	if sess != nil && sess.Remember {
		ttl = rememberTTL
	}
	maxAge := int(ttl / time.Second)

	replaceCookie(w.Header(), sessionCookie)
	replaceCookie(w.Header(), csrfCookie)

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    sess.ID,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
	// Readable by the frontend: axios mirrors this value into X-XSRF-TOKEN.
	http.SetCookie(w, &http.Cookie{
		Name:     csrfCookie,
		Value:    sess.CSRF,
		Path:     "/",
		MaxAge:   7200,
		HttpOnly: false,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

// replaceCookie drops any pending Set-Cookie header for name so a value set
// earlier in the request cannot shadow the current one.
func replaceCookie(h http.Header, name string) {
	values := h.Values("Set-Cookie")
	if len(values) == 0 {
		return
	}
	h.Del("Set-Cookie")
	for _, v := range values {
		if strings.HasPrefix(v, name+"=") {
			continue
		}
		h.Add("Set-Cookie", v)
	}
}

func clientIP(r *http.Request) string {
	if v := r.Header.Get("X-Forwarded-For"); v != "" {
		for i := 0; i < len(v); i++ {
			if v[i] == ',' {
				return v[:i]
			}
		}
		return v
	}
	if v := r.Header.Get("X-Real-IP"); v != "" {
		return v
	}
	host := r.RemoteAddr
	for i := len(host) - 1; i >= 0; i-- {
		if host[i] == ':' {
			return host[:i]
		}
	}
	return host
}
