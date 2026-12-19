package app

import (
	"bytes"
	"context"
	"crypto/subtle"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type ctxKey int

const sessionCtxKey ctxKey = iota

// Server owns the HTTP surface and its dependencies. It implements
// http.Handler, so the binary is a complete application server.
type Server struct {
	cfg     Config
	db      *DB
	assets  assets
	version string

	static  map[string]any
	log     *slog.Logger
	public  fs.FS
	handler http.Handler
}

// New wires the application: database, schema, embedded frontend, seed data
// and routes. It is the only constructor; nothing is global.
func New(cfg Config, public fs.FS, logger *slog.Logger) (*Server, error) {
	db, err := Open(cfg.DBDriver, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	if err := db.migrate(context.Background()); err != nil {
		db.Close()
		return nil, err
	}
	a, version, err := loadAssets(public)
	if err != nil {
		db.Close()
		return nil, err
	}
	static, err := loadStaticData()
	if err != nil {
		db.Close()
		return nil, err
	}
	if err := os.MkdirAll(cfg.MediaDir, 0o755); err != nil {
		db.Close()
		return nil, fmt.Errorf("create media directory: %w", err)
	}

	s := &Server{
		cfg:     cfg,
		db:      db,
		assets:  a,
		version: version,
		static:  static,
		log:     logger,
		public:  public,
	}
	if err := s.seed(context.Background()); err != nil {
		db.Close()
		return nil, err
	}
	s.handler = s.routes()
	return s, nil
}

func (s *Server) Close() error { return s.db.Close() }

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if s.serveStatic(w, r) {
		return
	}
	sess := s.loadSession(r.Context(), r)
	ctx := context.WithValue(r.Context(), sessionCtxKey, sess)
	ctx = context.WithValue(ctx, jsonBodyCtxKey{}, &jsonBodyCache{})
	r = r.WithContext(ctx)

	w.Header().Set("X-Frame-Options", "SAMEORIGIN")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
	s.setSessionCookies(w, sess)

	if !csrfValid(r, sess) {
		// Laravel answers a bad CSRF token with 419, a status Go has no
		// constant for. The frontend keys off the number, not the text.
		http.Error(w, "CSRF token mismatch.", 419)
		return
	}

	applyMethodOverride(r)

	rec := &statusWriter{ResponseWriter: w, status: http.StatusOK, srv: s, sess: sess}
	s.handler.ServeHTTP(rec, r)

	if err := s.saveSession(r.Context(), r, sess); err != nil {
		s.log.Error("save session", "err", err)
	}
}

// applyMethodOverride mirrors Laravel's method spoofing. The generated
// Inertia <Form> helpers submit a POST whose real verb is in `_method` in the
// query string; classic HTML forms put it in the body. Without this, forms
// such as the workspace settings form hit a route registered only for PUT and
// Go's ServeMux answers 405.
func applyMethodOverride(r *http.Request) {
	if r.Method != http.MethodPost {
		return
	}
	method := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("_method")))
	if method == "" {
		method = strings.ToUpper(strings.TrimSpace(r.Header.Get("X-HTTP-Method-Override")))
	}
	if method == "" && strings.HasPrefix(r.Header.Get("Content-Type"), "application/x-www-form-urlencoded") {
		if r.ParseForm() == nil {
			method = strings.ToUpper(strings.TrimSpace(r.PostForm.Get("_method")))
		}
	}
	switch method {
	case http.MethodPut, http.MethodPatch, http.MethodDelete:
		r.Method = method
	}
}

type statusWriter struct {
	http.ResponseWriter
	status      int
	srv         *Server
	sess        *Session
	wroteHeader bool
}

func (w *statusWriter) WriteHeader(code int) {
	if !w.wroteHeader {
		// Login and logout rotate the CSRF token after the handler starts;
		// rewrite the cookies just before the headers go out so the browser
		// receives the token that matches the stored session.
		if w.srv != nil && w.sess != nil {
			w.srv.setSessionCookies(w.ResponseWriter, w.sess)
		}
		w.wroteHeader = true
	}
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}

func sessionFrom(ctx context.Context) *Session {
	sess, _ := ctx.Value(sessionCtxKey).(*Session)
	return sess
}

func csrfValid(r *http.Request, sess *Session) bool {
	switch r.Method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	}
	// The public API and MCP authenticate with bearer tokens, not a browser
	// session, so they must not require the XSRF cookie/header pair.
	if strings.HasPrefix(r.URL.Path, "/api/v1/") || strings.HasPrefix(r.URL.Path, "/mcp/") || r.URL.Path == "/oauth/token" || r.URL.Path == "/oauth/register" {
		return true
	}
	if r.Header.Get("Authorization") != "" {
		return true
	}
	got := r.Header.Get("X-XSRF-TOKEN")
	if got == "" {
		got = r.Header.Get("X-CSRF-TOKEN")
	}
	if got == "" {
		got = r.FormValue("_token")
	}
	return got != "" && subtle.ConstantTimeCompare([]byte(got), []byte(sess.CSRF)) == 1
}

// serveStatic answers immutable frontend assets without touching sessions.
func (s *Server) serveStatic(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		return false
	}
	p := r.URL.Path
	switch {
	case strings.HasPrefix(p, "/build/"):
		s.fileFrom(w, r, "build", strings.TrimPrefix(p, "/build/"), true)
		return true
	case strings.HasPrefix(p, "/images/"):
		s.fileFrom(w, r, "images", strings.TrimPrefix(p, "/images/"), false)
		return true
	case p == "/favicon.ico" || p == "/favicon.svg" || p == "/apple-touch-icon.png" || p == "/robots.txt":
		s.fileFrom(w, r, ".", strings.TrimPrefix(p, "/"), false)
		return true
	}
	return false
}

func (s *Server) fileFrom(w http.ResponseWriter, r *http.Request, dir, name string, immutable bool) {
	clean := path.Clean("/" + name)
	if strings.Contains(clean, "..") {
		http.NotFound(w, r)
		return
	}
	name = strings.TrimPrefix(path.Join(dir, clean), "/")
	info, err := fs.Stat(s.public, name)
	if err != nil || info.IsDir() {
		http.NotFound(w, r)
		return
	}
	body, err := fs.ReadFile(s.public, name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if immutable {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=86400")
	}
	http.ServeContent(w, r, info.Name(), info.ModTime(), bytes.NewReader(body))
}

func (s *Server) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	mux.HandleFunc("GET /up", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("GET /source", s.sourceArchive)

	// Auth
	mux.HandleFunc("GET /login", s.loginPage)
	mux.HandleFunc("POST /login", s.loginSubmit)
	mux.HandleFunc("POST /logout", s.logout)
	mux.HandleFunc("GET /forgot-password", s.forgotPasswordPage)
	mux.HandleFunc("GET /reset-password/{token}", s.resetPasswordPage)
	mux.HandleFunc("GET /register", s.registerPage)

	// Home and publishing
	mux.HandleFunc("GET /{$}", s.home)
	mux.HandleFunc("GET /schedule", s.scheduleIndex)
	mux.HandleFunc("GET /schedule/calendar", s.calendar)
	mux.HandleFunc("GET /schedule/calendar/{view}", s.calendar)
	mux.HandleFunc("GET /schedule/board", s.board)

	// Channels
	mux.HandleFunc("GET /settings/workspace/channels", s.channelsPage)
	mux.HandleFunc("GET /channels/{account}/grid", s.channelGrid)
	mux.HandleFunc("GET /channels/{account}/calendar", s.channelCalendar)
	mux.HandleFunc("GET /channels/{account}/calendar/{view}", s.channelCalendar)
	mux.HandleFunc("GET /channels/{account}/board", s.channelBoard)
	mux.HandleFunc("GET /channels/{account}/settings", s.channelSettings)
	mux.HandleFunc("GET /channels/{account}/insights", s.channelInsights)
	mux.HandleFunc("GET /channels/{account}/publish", s.channelPublish)
	mux.HandleFunc("PUT /channels/{account}/posting-schedule", s.channelScheduleUpdate)
	mux.HandleFunc("POST /channels/{account}/posting-schedule/copy", s.channelScheduleCopy)
	mux.HandleFunc("POST /channels/{account}/posting-schedule/generate", s.channelScheduleGenerate)
	mux.HandleFunc("DELETE /channels/{account}", s.channelDisconnect)

	// Settings
	mux.HandleFunc("GET /settings/profile", s.profilePage)
	mux.HandleFunc("GET /settings/preferences", s.preferencesPage)
	mux.HandleFunc("GET /settings/profile/notifications", s.notificationsPage)
	mux.HandleFunc("GET /settings/workspace", s.workspaceSettingsPage)
	mux.HandleFunc("GET /settings/workspace/labels", s.labelsPage)
	mux.HandleFunc("GET /settings/workspace/signatures", s.signaturesPage)
	mux.HandleFunc("GET /settings/workspace/members", s.membersPage)
	mux.HandleFunc("GET /settings/workspace/webhooks", s.webhooksPage)
	mux.HandleFunc("GET /settings/workspace/webhooks/{webhook}", s.webhookShow)
	mux.HandleFunc("GET /settings/workspace/api-keys", s.apiKeysPage)
	mux.HandleFunc("GET /settings/workspace/mcp", s.mcpPage)
	mux.HandleFunc("GET /settings/account/billing", s.billingPage)

	// Create
	mux.HandleFunc("GET /create/ideas", s.ideasPage)
	mux.HandleFunc("GET /create/ideas/new", s.ideasPage)
	mux.HandleFunc("GET /create/ideas/{idea}", s.ideasPage)
	mux.HandleFunc("POST /create/ideas", s.ideaCreate)
	mux.HandleFunc("DELETE /create/ideas", s.ideaBulkDelete)
	mux.HandleFunc("PUT /create/ideas/{idea}", s.ideaUpdate)
	mux.HandleFunc("DELETE /create/ideas/{idea}", s.ideaDelete)
	mux.HandleFunc("POST /create/ideas/{idea}/duplicate", s.ideaDuplicate)
	mux.HandleFunc("PUT /create/ideas/{idea}/move", s.ideaMove)
	mux.HandleFunc("POST /create/idea-stages", s.ideaStageCreate)
	mux.HandleFunc("PUT /create/idea-stages/order", s.ideaStageReorder)
	mux.HandleFunc("PUT /create/idea-stages/{ideaStage}", s.ideaStageUpdate)
	mux.HandleFunc("DELETE /create/idea-stages/{ideaStage}", s.ideaStageDelete)
	mux.HandleFunc("GET /create/templates", s.templatePage)
	mux.HandleFunc("GET /create/templates/picker", s.templatePicker)
	mux.HandleFunc("POST /create/templates", s.templateCreate)
	mux.HandleFunc("PUT /create/templates/{postTemplate}", s.templateUpdate)
	mux.HandleFunc("DELETE /create/templates/{postTemplate}", s.templateDelete)
	mux.HandleFunc("POST /create/templates/{postTemplate}/duplicate", s.templateDuplicate)
	mux.HandleFunc("POST /create/templates/library/{key}/duplicate", s.templateLibraryDuplicate)
	mux.HandleFunc("GET /create/feeds", s.feedsPage)
	mux.HandleFunc("POST /create/feeds", s.feedStore)
	mux.HandleFunc("POST /create/feeds/refresh", s.feedRefresh)
	mux.HandleFunc("PUT /create/feeds/{rssFeed}", s.feedUpdate)
	mux.HandleFunc("DELETE /create/feeds/{rssFeed}", s.feedDelete)
	mux.HandleFunc("POST /create/feed-collections", s.feedCollectionStore)
	mux.HandleFunc("PUT /create/feed-collections/{rssFeedCollection}", s.feedCollectionUpdate)
	mux.HandleFunc("DELETE /create/feed-collections/{rssFeedCollection}", s.feedCollectionDelete)
	mux.HandleFunc("POST /create/feed-items/{rssFeedItem}/idea", s.feedItemIdea)
	mux.HandleFunc("POST /create/feed-items/{rssFeedItem}/import-image", s.feedItemImportImage)

	// Insights and repurposing
	mux.HandleFunc("GET /insights", s.insightsPage)
	mux.HandleFunc("GET /repurposes", s.repurposesPage)
	mux.HandleFunc("POST /repurposes", s.repurposeCreate)
	mux.HandleFunc("GET /repurposes/{repurpose}", s.repurposeShow)
	mux.HandleFunc("PUT /repurposes/{repurpose}", s.repurposeUpdate)
	mux.HandleFunc("POST /repurposes/{repurpose}/activate", s.repurposeActivate)
	mux.HandleFunc("POST /repurposes/{repurpose}/pause", s.repurposePause)
	mux.HandleFunc("POST /repurposes/{repurpose}/resume", s.repurposeResume)
	mux.HandleFunc("POST /repurposes/{repurpose}/disable", s.repurposeDisable)
	mux.HandleFunc("DELETE /repurposes/{repurpose}", s.repurposeDelete)

	// Workspaces
	mux.HandleFunc("GET /workspaces", s.workspacesPage)
	mux.HandleFunc("POST /workspaces", s.workspaceStore)
	mux.HandleFunc("POST /workspaces/creation-check", s.workspaceCreationCheck)
	mux.HandleFunc("GET /workspaces/create", s.workspaceCreatePage)
	mux.HandleFunc("DELETE /workspaces/{workspace}", s.workspaceDestroy)

	// Account actions used by the real frontend.
	mux.HandleFunc("PUT /settings/profile", s.profileUpdate)
	mux.HandleFunc("PUT /settings/preferences", s.preferencesUpdate)
	mux.HandleFunc("PUT /settings/workspace", s.workspaceUpdate)
	mux.HandleFunc("PUT /settings/profile/password", s.passwordUpdate)
	mux.HandleFunc("POST /settings/workspace/labels", s.labelCreate)
	mux.HandleFunc("PUT /settings/workspace/labels/{label}", s.labelUpdate)
	mux.HandleFunc("DELETE /settings/workspace/labels/{label}", s.labelDelete)
	mux.HandleFunc("POST /settings/workspace/signatures", s.signatureCreate)
	mux.HandleFunc("PUT /settings/workspace/signatures/{signature}", s.signatureUpdate)
	mux.HandleFunc("DELETE /settings/workspace/signatures/{signature}", s.signatureDelete)
	mux.HandleFunc("POST /settings/workspace/webhooks", s.webhookCreate)
	mux.HandleFunc("DELETE /settings/workspace/webhooks/{webhook}", s.webhookDelete)
	mux.HandleFunc("POST /settings/workspace/api-keys", s.apiKeyCreate)
	mux.HandleFunc("DELETE /settings/workspace/api-keys/{token}", s.apiKeyDelete)
	mux.HandleFunc("POST /settings/workspace/members/invites", s.inviteCreate)
	mux.HandleFunc("DELETE /settings/workspace/members/invites/{invite}", s.inviteDelete)
	mux.HandleFunc("PUT /settings/workspace/members/{user}", s.memberUpdate)
	mux.HandleFunc("DELETE /settings/workspace/members/{user}", s.memberRemove)
	mux.HandleFunc("PUT /settings/workspace/webhooks/{webhook}", s.webhookUpdate)
	mux.HandleFunc("POST /settings/workspace/webhooks/{webhook}/send-test", s.webhookSendTest)
	mux.HandleFunc("POST /settings/workspace/webhooks/{webhook}/rotate-secret", s.webhookRotateSecret)
	mux.HandleFunc("POST /settings/workspace/webhooks/{webhook}/logs/{webhookLog}/replay", s.webhookReplay)
	mux.HandleFunc("POST /settings/workspace/api-keys/{tokenId}/regenerate", s.apiKeyRegenerate)
	mux.HandleFunc("DELETE /settings/workspace/mcp/{client}", s.mcpDisconnect)
	mux.HandleFunc("GET /settings/workspace/mcp/prompt", s.mcpPromptShow)
	mux.HandleFunc("POST /settings/workspace/mcp/prompt", s.mcpPromptStore)
	mux.HandleFunc("PUT /settings/language", s.profileLanguage)
	mux.HandleFunc("POST /settings/profile/photo", s.profilePhotoUpload)
	mux.HandleFunc("DELETE /settings/profile/photo", s.profilePhotoDelete)
	mux.HandleFunc("DELETE /settings/profile", s.profileDestroy)
	mux.HandleFunc("DELETE /settings/profile/sessions", s.sessionsDestroyOthers)
	mux.HandleFunc("GET /settings/profile/connected-accounts/{provider}/connect", s.connectedAccountConnect)
	mux.HandleFunc("DELETE /settings/profile/connected-accounts/{provider}", s.connectedAccountDestroy)
	mux.HandleFunc("PATCH /settings/profile/notifications", s.notificationsUpdate)

	// Posts and channel data consumed by the calendar, board and composer.
	mux.HandleFunc("POST /posts", s.postCreate)
	mux.HandleFunc("PUT /posts/{post}", s.postUpdate)
	mux.HandleFunc("PUT /posts/{post}/schedule", s.postSchedule)
	mux.HandleFunc("DELETE /posts/{post}", s.postDelete)
	mux.HandleFunc("POST /posts/{post}/duplicate", s.postDuplicate)
	mux.HandleFunc("PATCH /posts/{post}/labels", s.postLabels)
	mux.HandleFunc("PUT /posts/{post}/approve", s.postApprove)
	mux.HandleFunc("PUT /posts/{post}/reject", s.postReject)
	mux.HandleFunc("PUT /posts/{post}/recurrence", s.postRecurrenceUpdate)
	mux.HandleFunc("DELETE /posts/{post}/recurrence", s.postRecurrenceDestroy)
	mux.HandleFunc("GET /posts/{post}/group", s.postGroupShow)
	mux.HandleFunc("GET /posts/{post}/notes/mentionables", s.postNoteMentionables)
	mux.HandleFunc("POST /posts/{post}/notes", s.postNoteCreate)
	mux.HandleFunc("GET /posts/{post}/notes/{note}", s.postNoteShow)
	mux.HandleFunc("PUT /posts/{post}/notes/{note}", s.postNoteUpdate)
	mux.HandleFunc("DELETE /posts/{post}/notes/{note}", s.postNoteDelete)
	mux.HandleFunc("PUT /posts/{post}/notes/{note}/reactions", s.postNoteReaction)
	mux.HandleFunc("DELETE /posts/{post}/notes/{note}/reactions", s.postNoteReaction)
	mux.HandleFunc("GET /api/v1/posts/{post}", s.apiPostShow)
	mux.HandleFunc("GET /posts/composer/live", s.composerLive)
	mux.HandleFunc("GET /posts/composer/accounts/{account}", s.composerAccount)
	mux.HandleFunc("POST /posts/link-preview", s.linkPreview)
	mux.HandleFunc("POST /posts/ai/assist", s.aiDisabled)

	// Public API (bearer token, no browser session)
	mux.HandleFunc("GET /api/v1/workspace", s.apiWorkspaceShow)
	mux.HandleFunc("GET /api/v1/social-accounts", s.apiSocialAccountsIndex)
	mux.HandleFunc("GET /api/v1/posts", s.apiPostsIndex)
	mux.HandleFunc("POST /api/v1/posts", s.apiPostCreate)
	mux.HandleFunc("PUT /api/v1/posts/{post}", s.apiPostUpdate)
	mux.HandleFunc("DELETE /api/v1/posts/{post}", s.apiPostDelete)
	mux.HandleFunc("POST /api/v1/posts/{post}/publish", s.apiPostPublish)
	mux.HandleFunc("POST /api/v1/posts/batch", s.apiPostBatch)
	mux.HandleFunc("PATCH /api/v1/posts/{post}/recurrence", s.apiPostRecurrenceUpdate)
	mux.HandleFunc("DELETE /api/v1/posts/{post}/recurrence", s.apiPostRecurrenceDelete)
	mux.HandleFunc("GET /api/v1/posts/{post}/notes", s.apiNotesIndex)
	mux.HandleFunc("POST /api/v1/posts/{post}/notes", s.apiNoteCreate)
	mux.HandleFunc("GET /api/v1/posts/{post}/notes/{note}", s.apiNoteShow)
	mux.HandleFunc("PUT /api/v1/posts/{post}/notes/{note}", s.apiNoteUpdate)
	mux.HandleFunc("DELETE /api/v1/posts/{post}/notes/{note}", s.apiNoteDelete)
	mux.HandleFunc("POST /api/v1/posts/{post}/approve", s.apiPostApprove)
	mux.HandleFunc("POST /api/v1/posts/{post}/reject", s.apiPostReject)
	mux.HandleFunc("GET /api/v1/ideas", s.apiIdeasIndex)
	mux.HandleFunc("POST /api/v1/ideas", s.apiIdeaCreate)
	mux.HandleFunc("GET /api/v1/ideas/{idea}", s.apiIdeaShow)
	mux.HandleFunc("PUT /api/v1/ideas/{idea}", s.apiIdeaUpdate)
	mux.HandleFunc("DELETE /api/v1/ideas/{idea}", s.apiIdeaDelete)
	mux.HandleFunc("DELETE /api/v1/ideas", s.apiIdeasBulkDelete)
	mux.HandleFunc("POST /api/v1/ideas/{idea}/duplicate", s.apiIdeaDuplicate)
	mux.HandleFunc("PUT /api/v1/ideas/{idea}/move", s.apiIdeaMove)
	mux.HandleFunc("GET /api/v1/idea-stages", s.apiIdeaStagesIndex)
	mux.HandleFunc("POST /api/v1/idea-stages", s.apiIdeaStageCreate)
	mux.HandleFunc("PUT /api/v1/idea-stages/order", s.apiIdeaStageReorder)
	mux.HandleFunc("PUT /api/v1/idea-stages/{ideaStage}", s.apiIdeaStageUpdate)
	mux.HandleFunc("DELETE /api/v1/idea-stages/{ideaStage}", s.apiIdeaStageDelete)
	mux.HandleFunc("GET /api/v1/labels", s.apiLabelsIndex)
	mux.HandleFunc("POST /api/v1/labels", s.apiLabelCreate)
	mux.HandleFunc("PUT /api/v1/labels/{label}", s.apiLabelUpdate)
	mux.HandleFunc("DELETE /api/v1/labels/{label}", s.apiLabelDelete)
	mux.HandleFunc("GET /api/v1/signatures", s.apiSignaturesIndex)
	mux.HandleFunc("POST /api/v1/signatures", s.apiSignatureCreate)
	mux.HandleFunc("PUT /api/v1/signatures/{signature}", s.apiSignatureUpdate)
	mux.HandleFunc("DELETE /api/v1/signatures/{signature}", s.apiSignatureDelete)
	mux.HandleFunc("GET /api/v1/content-types", s.apiContentTypes)
	mux.HandleFunc("GET /api/v1/analytics", s.apiAnalyticsReport)
	mux.HandleFunc("GET /api/v1/webhooks", s.apiWebhooksIndex)
	mux.HandleFunc("POST /api/v1/webhooks", s.apiWebhookCreate)
	mux.HandleFunc("GET /api/v1/webhooks/{webhook}", s.apiWebhookShow)
	mux.HandleFunc("PUT /api/v1/webhooks/{webhook}", s.apiWebhookUpdate)
	mux.HandleFunc("DELETE /api/v1/webhooks/{webhook}", s.apiWebhookDelete)
	mux.HandleFunc("POST /api/v1/webhooks/{webhook}/rotate-secret", s.apiWebhookRotateSecret)
	mux.HandleFunc("GET /api/v1/webhooks/{webhook}/logs", s.apiWebhookLogs)
	mux.HandleFunc("GET /api/v1/api-keys", s.apiKeysIndex)
	mux.HandleFunc("POST /api/v1/api-keys", s.apiTokenCreate)
	mux.HandleFunc("DELETE /api/v1/api-keys/{apiToken}", s.apiTokenDelete)
	mux.HandleFunc("GET /api/v1/channels/{account}/posting-schedule", s.apiChannelPostingScheduleShow)
	mux.HandleFunc("PUT /api/v1/channels/{account}/posting-schedule", s.apiChannelPostingScheduleUpdate)
	mux.HandleFunc("GET /api/v1/channels/{account}/queue/slots", s.apiChannelQueueSlots)

	// MCP (Streamable HTTP) and the OAuth discovery the connectors expect.
	mux.HandleFunc("/mcp/trypost", s.mcpEndpoint)
	mux.HandleFunc("GET /.well-known/oauth-protected-resource", s.oauthProtectedResource)
	mux.HandleFunc("GET /.well-known/oauth-protected-resource/mcp/trypost", s.oauthProtectedResource)
	mux.HandleFunc("GET /.well-known/oauth-authorization-server", s.oauthServerMetadata)
	mux.HandleFunc("POST /oauth/register", s.oauthRegister)
	mux.HandleFunc("GET /oauth/authorize", s.oauthAuthorize)
	mux.HandleFunc("POST /oauth/authorize", s.oauthAuthorize)
	mux.HandleFunc("POST /oauth/token", s.oauthToken)

	// Media
	mux.HandleFunc("POST /api/v1/uploads", s.mediaUpload)
	mux.HandleFunc("POST /media/chunked", s.mediaUpload)
	mux.HandleFunc("POST /media/imports", s.mediaImport)
	mux.HandleFunc("GET /media/imports/{import}", s.mediaImportShow)
	mux.HandleFunc("GET /media", s.mediaLibraryPage)
	mux.HandleFunc("POST /api/v1/posts/link-preview/media", s.mediaImport)
	mux.HandleFunc("POST /posts/link-preview/media", s.mediaImport)
	mux.HandleFunc("GET /storage/{path...}", s.mediaServe)

	// Workspace switch
	mux.HandleFunc("PUT /workspaces/{workspace}", s.workspaceSwitch)

	// Social connections are wired in connect.go; the routes stay stable.
	s.registerConnectRoutes(mux)
	s.registerMiscRoutes(mux)

	return s.recoverMiddleware(mux)
}

func (s *Server) recoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				s.log.Error("panic", "path", r.URL.Path, "value", rec)
				http.Error(w, "Something went wrong.", http.StatusInternalServerError)
			}
		}()
		start := time.Now()
		rec := &statusWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(rec, r)
		s.log.Info("http", "method", r.Method, "path", r.URL.Path, "status", rec.status, "duration_ms", time.Since(start).Milliseconds())
	})
}

// seed creates the first account, workspace and user on an empty database so a
// self-hosted instance is usable immediately. It is idempotent.
func (s *Server) seed(ctx context.Context) error {
	var count int
	if err := s.db.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&count); err != nil {
		return fmt.Errorf("count users: %w", err)
	}
	if count > 0 {
		return nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(s.cfg.AdminPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	now := nowISO()
	accountID, userID, workspaceID := newID(), newID(), newID()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmts := []struct {
		q    string
		args []any
	}{
		{`INSERT INTO accounts (id, owner_id, name, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
			[]any{accountID, userID, s.cfg.AdminName + "'s Account", now, now}},
		{`INSERT INTO users (id, name, email, email_verified_at, password, account_id, current_workspace_id, created_at, updated_at)
		  VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			[]any{userID, s.cfg.AdminName, s.cfg.AdminEmail, now, string(hash), accountID, workspaceID, now, now}},
		{`INSERT INTO workspaces (id, account_id, user_id, name, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
			[]any{workspaceID, accountID, userID, s.cfg.AdminName + "'s Workspace", now, now}},
		{`INSERT INTO user_workspace (user_id, workspace_id, is_admin, requires_approval, created_at, updated_at) VALUES (?, ?, 1, 0, ?, ?)`,
			[]any{userID, workspaceID, now, now}},
		{`INSERT INTO notification_preferences (id, user_id, created_at, updated_at) VALUES (?, ?, ?, ?)`,
			[]any{newID(), userID, now, now}},
	}
	for _, st := range stmts {
		if _, err := tx.ExecContext(ctx, s.db.rebind(st.q), st.args...); err != nil {
			return fmt.Errorf("seed: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}

	stages := []string{"To Do", "In Progress", "Done"}
	for i, name := range stages {
		if _, err := s.db.Exec(ctx,
			`INSERT INTO idea_stages (id, workspace_id, name, sort_position, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)`,
			newID(), workspaceID, name, i, now, now); err != nil {
			return fmt.Errorf("seed idea stages: %w", err)
		}
	}

	s.log.Info("seeded first account", "email", s.cfg.AdminEmail, "workspace", s.cfg.AdminName+"'s Workspace")
	if os.Getenv("TRYPOST_ADMIN_PASSWORD") == "" {
		s.log.Warn("TRYPOST_ADMIN_PASSWORD is not set; using the development default password")
	}
	return nil
}

// home mirrors the upstream redirect: authenticated users land on the calendar,
// everyone else is sent to sign in.
func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	_ = u
	http.Redirect(w, r, "/schedule/calendar", http.StatusFound)
}
