package app

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func (s *Server) loginPage(w http.ResponseWriter, r *http.Request) {
	sess := sessionFrom(r.Context())
	if sess != nil && sess.UserID != "" {
		if _, err := s.userByID(r.Context(), sess.UserID); err == nil {
			http.Redirect(w, r, "/schedule/calendar", http.StatusFound)
			return
		}
	}
	if sess != nil {
		if next := safeReturnTo(r.URL.Query().Get("redirect")); next != "" {
			sess.LoginRedirect = next
			sess.dirty = true
		}
	}
	props := map[string]any{
		"status": flashString(sess, "status"),
		"email":  nullableString(r.URL.Query().Get("email")),
		"invite": nullableString(r.URL.Query().Get("invite")),
	}
	s.render(w, r, sess, nil, "auth/Login", props)
}

func (s *Server) loginSubmit(w http.ResponseWriter, r *http.Request) {
	sess := sessionFrom(r.Context())
	email := strings.ToLower(strings.TrimSpace(formOrJSONValue(r, "email")))
	password := formOrJSONValue(r, "password")

	if email == "" || password == "" {
		errors := map[string]string{}
		if email == "" {
			errors["email"] = "The email field is required."
		}
		if password == "" {
			errors["password"] = "The password field is required."
		}
		s.loginError(w, r, errors)
		return
	}

	u, err := s.userByEmail(r.Context(), email)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)) != nil {
		s.loginError(w, r, map[string]string{"email": "These credentials do not match our records."})
		return
	}

	if locale := formOrJSONValue(r, "locale"); locale != "" {
		if _, err := s.db.Exec(r.Context(), `UPDATE users SET locale = ?, updated_at = ? WHERE id = ?`, locale, nowISO(), u.ID); err == nil {
			u.Locale = locale
		}
	}

	s.regenerateSession(r.Context(), sess)
	sess.UserID = u.ID
	sess.Errors = nil
	sess.Remember = truthy(formOrJSONValue(r, "remember"))
	sess.dirty = true

	target := "/schedule/calendar"
	if sess.LoginRedirect != "" {
		target = sess.LoginRedirect
		sess.LoginRedirect = ""
		sess.dirty = true
	} else if next := safeReturnTo(formOrJSONValue(r, "redirect")); next != "" {
		target = next
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
}

// loginError answers the Inertia <Form> the way Laravel does, with a 422 and
// field errors, so the login page shows them without a round trip to /login.
func (s *Server) loginError(w http.ResponseWriter, r *http.Request, errors map[string]string) {
	if wantsJSON(r) {
		message := "The given data was invalid."
		for _, value := range errors {
			message = value
			break
		}
		w.Header().Set("X-Inertia", "true")
		writeJSONStatus(w, http.StatusUnprocessableEntity, map[string]any{"message": message, "errors": errors})
		return
	}
	sess := sessionFrom(r.Context())
	if sess != nil {
		sess.Errors = errors
		sess.dirty = true
	}
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	sess := sessionFrom(r.Context())
	s.destroySession(r.Context(), sess)
	if sess != nil {
		sess.UserID = ""
		sess.Remember = false
		sess.CSRF = newToken()
		sess.dirty = true
	}
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (s *Server) registerPage(w http.ResponseWriter, r *http.Request) {
	// Self-hosted instances are invitation-only, matching the upstream
	// registration gate. The first account is seeded from the environment.
	http.NotFound(w, r)
}

func (s *Server) forgotPasswordPage(w http.ResponseWriter, r *http.Request) {
	sess := sessionFrom(r.Context())
	if sess != nil && sess.UserID != "" {
		http.Redirect(w, r, "/schedule/calendar", http.StatusFound)
		return
	}
	s.render(w, r, sess, nil, "auth/ForgotPassword", map[string]any{
		"status": flashString(sess, "status"),
	})
}

func (s *Server) resetPasswordPage(w http.ResponseWriter, r *http.Request) {
	sess := sessionFrom(r.Context())
	props := map[string]any{
		"email": nullableString(r.URL.Query().Get("email")),
		"token": r.PathValue("token"),
	}
	s.render(w, r, sess, nil, "auth/ResetPassword", props)
}

func flashString(sess *Session, key string) any {
	if sess == nil {
		return nil
	}
	if v, ok := sess.Flash[key]; ok {
		return v
	}
	return nil
}

func hashPassword(password string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func passwordMatches(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
