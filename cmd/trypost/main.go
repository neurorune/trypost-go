// Command trypost is the whole server: REST API, MCP endpoint, publishing
// worker and migrations in one binary.
package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/neurorune/trypost-go/internal/api"
	"github.com/neurorune/trypost-go/internal/config"
	"github.com/neurorune/trypost-go/internal/domain"
	"github.com/neurorune/trypost-go/internal/mcp"
	medialib "github.com/neurorune/trypost-go/internal/media"
	"github.com/neurorune/trypost-go/internal/oauth"
	"github.com/neurorune/trypost-go/internal/publish"
	"github.com/neurorune/trypost-go/internal/scheduler"
	"github.com/neurorune/trypost-go/internal/secret"
	"github.com/neurorune/trypost-go/internal/service"
	"github.com/neurorune/trypost-go/internal/store"
	"github.com/neurorune/trypost-go/internal/store/sqlstore"
	"github.com/neurorune/trypost-go/internal/web"
)

// version is set with -ldflags "-X main.version=...".
var version = "0.1.0-dev"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "trypost:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		usage()
		return nil
	}
	switch args[0] {
	case "serve":
		return cmdServe(args[1:])
	case "migrate":
		return cmdMigrate(args[1:])
	case "mcp":
		return cmdMCP(args[1:])
	case "token":
		return cmdToken(args[1:])
	case "keygen":
		return cmdKeygen()
	case "version", "-v", "--version":
		fmt.Println(version)
		return nil
	case "help", "-h", "--help":
		usage()
		return nil
	default:
		usage()
		return fmt.Errorf("unknown command %q", args[0])
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `trypost - lightweight social media scheduler

Usage:
  trypost serve            run the API, MCP endpoint and publishing worker
  trypost mcp              run the MCP server over stdio
  trypost migrate          apply database migrations
  trypost token create     mint a workspace API token
  trypost keygen           print a new encryption key
  trypost version

Environment:
  TRYPOST_DB=postgres|mariadb|sqlite   database driver (default sqlite)
  TRYPOST_DATABASE_URL                 driver DSN; sqlite defaults to trypost.db
  TRYPOST_ENCRYPTION_KEY               base64 32-byte key (trypost keygen)
  TRYPOST_BOOTSTRAP_TOKEN              initial bearer token
  TRYPOST_BOOTSTRAP_WORKSPACE          workspace name (default "Default")
  TRYPOST_ADDR                         listen address (default :8080)
  TRYPOST_WORKERS                      publishing concurrency (default 4)
`)
}

type app struct {
	cfg       config.Config
	log       *slog.Logger
	store     store.Store
	posts     *service.Posts
	channels  *service.Channels
	tokens    *service.Tokens
	registry  *publish.Registry
	media     *medialib.Service
	oauth     *service.OAuth
	workspace *domain.Workspace
}

func setup() (*app, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	log := newLogger(cfg.LogLevel)

	cipher, err := secret.New(cfg.EncryptionKey)
	if err != nil {
		return nil, err
	}
	dialect, err := sqlstore.ParseDialect(cfg.DBDriver)
	if err != nil {
		return nil, err
	}
	st, err := sqlstore.Open(context.Background(), dialect, cfg.DatabaseURL, cipher, log)
	if err != nil {
		return nil, err
	}
	if cfg.AutoMigrate {
		if err := st.Migrate(context.Background()); err != nil {
			st.Close()
			return nil, err
		}
	}
	ws, err := st.EnsureWorkspace(context.Background(), cfg.BootstrapName)
	if err != nil {
		st.Close()
		return nil, err
	}
	mediaSvc, err := medialib.New(st, cfg.MediaDir, cfg.PublicURL, cfg.MaxUploadBytes)
	if err != nil {
		st.Close()
		return nil, err
	}
	// OAuth state must survive restarts, so derive a stable HMAC key from the
	// encryption key instead of using an ephemeral random one.
	stateKey := sha256.Sum256(append(append([]byte(nil), cfg.EncryptionKey...), []byte("trypost-oauth-state")...))
	oauthManager := oauth.NewManager(
		&http.Client{Timeout: cfg.HTTPTimeout},
		cfg.PublicURL,
		stateKey[:],
	)
	channels := service.NewChannels(st)
	a := &app{
		cfg: cfg, log: log, store: st, workspace: ws, media: mediaSvc,
		posts:    service.NewPosts(st, cfg.MaxAttempts, time.Now),
		channels: channels,
		tokens:   service.NewTokens(st),
		registry: publish.NewRegistry(publish.NewClient(cfg.HTTPTimeout)),
		oauth:    service.NewOAuth(oauthManager, channels, st),
	}
	if cfg.BootstrapToken != "" {
		if len(cfg.BootstrapToken) < 16 {
			log.Warn("TRYPOST_BOOTSTRAP_TOKEN is shorter than 16 characters")
		}
		if _, err := st.EnsureToken(context.Background(), ws.ID, "bootstrap", cfg.BootstrapToken, []string{"*"}); err != nil {
			st.Close()
			return nil, fmt.Errorf("store bootstrap token: %w", err)
		}
	}
	return a, nil
}

func (a *app) close() { a.store.Close() }

func cmdServe(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	mcpHTTP := fs.Bool("mcp-http", true, "mount the MCP endpoint at /mcp")
	if err := fs.Parse(args); err != nil {
		return err
	}
	a, err := setup()
	if err != nil {
		return err
	}
	defer a.close()

	if a.cfg.BootstrapToken == "" {
		a.log.Warn("no TRYPOST_BOOTSTRAP_TOKEN configured; create one with `trypost token create`")
	}

	handler := api.New(a.store, a.posts, a.channels, a.tokens, a.registry, a.log, version).WithMedia(a.media).WithOAuth(a.oauth).WithWeb(web.Handler()).Handler()
	if *mcpHTTP {
		handler = withMCP(handler, a)
	}

	srv := &http.Server{
		Addr:              a.cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	sched := scheduler.New(a.store, a.registry, a.log, a.cfg.Workers, a.cfg.PollInterval)
	sched.Tokens = a.oauth
	go sched.Run(ctx)

	errCh := make(chan error, 1)
	go func() {
		a.log.Info("listening", "addr", a.cfg.Addr, "db", a.cfg.DBDriver, "workers", a.cfg.Workers)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()
	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}
	a.log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

// withMCP authenticates the bearer token and binds the MCP session to that
// token's workspace, so HTTP MCP clients cannot cross tenants.
func withMCP(next http.Handler, a *app) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/mcp" {
			next.ServeHTTP(w, r)
			return
		}
		header := r.Header.Get("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			http.Error(w, "missing bearer token", http.StatusUnauthorized)
			return
		}
		token, err := a.tokens.Resolve(r.Context(), strings.TrimSpace(strings.TrimPrefix(header, "Bearer ")))
		if err != nil {
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}
		srv := mcp.New(a.store, a.posts, a.channels, token.WorkspaceID, a.log, version).WithMedia(a.media).WithOAuth(a.oauth)
		srv.ServeHTTP(w, r)
	})
}

func cmdMCP(args []string) error {
	fs := flag.NewFlagSet("mcp", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}
	a, err := setup()
	if err != nil {
		return err
	}
	defer a.close()

	workspaceID := a.cfg.MCPWorkspaceID
	if workspaceID == "" {
		workspaces, err := a.store.ListWorkspaces(context.Background())
		if err != nil {
			return err
		}
		if len(workspaces) == 0 {
			return errors.New("no workspace exists")
		}
		workspaceID = workspaces[0].ID
	}
	// MCP stdio owns stdout: every log line goes to stderr.
	srv := mcp.New(a.store, a.posts, a.channels, workspaceID, a.log, version).WithMedia(a.media).WithOAuth(a.oauth)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return srv.ServeStdio(ctx, os.Stdin, os.Stdout)
}

func cmdMigrate(args []string) error {
	fs := flag.NewFlagSet("migrate", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	log := newLogger(cfg.LogLevel)
	cipher, err := secret.New(cfg.EncryptionKey)
	if err != nil {
		return err
	}
	dialect, err := sqlstore.ParseDialect(cfg.DBDriver)
	if err != nil {
		return err
	}
	st, err := sqlstore.Open(context.Background(), dialect, cfg.DatabaseURL, cipher, log)
	if err != nil {
		return err
	}
	defer st.Close()
	if err := st.Migrate(context.Background()); err != nil {
		return err
	}
	fmt.Println("migrations applied for", cfg.DBDriver)
	return nil
}

func cmdToken(args []string) error {
	if len(args) == 0 || args[0] != "create" {
		return errors.New("usage: trypost token create [--name NAME] [--scopes posts:read,posts:write] [--workspace ID]")
	}
	fs := flag.NewFlagSet("token create", flag.ContinueOnError)
	name := fs.String("name", "cli", "token name")
	scopes := fs.String("scopes", "*", "comma-separated scopes")
	workspace := fs.String("workspace", "", "workspace id (default: bootstrap workspace)")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	a, err := setup()
	if err != nil {
		return err
	}
	defer a.close()
	workspaceID := *workspace
	if workspaceID == "" {
		workspaceID = a.cfg.MCPWorkspaceID
	}
	if workspaceID == "" {
		workspaceID = a.workspace.ID
	}
	scopeList := make([]string, 0)
	for _, s := range strings.Split(*scopes, ",") {
		if s = strings.TrimSpace(s); s != "" {
			scopeList = append(scopeList, s)
		}
	}
	plaintext, tok, err := a.tokens.Create(context.Background(), workspaceID, *name, scopeList, nil)
	if err != nil {
		return err
	}
	fmt.Println("workspace:", tok.WorkspaceID)
	fmt.Println("token:", plaintext)
	fmt.Println("store it now; it cannot be shown again")
	return nil
}

func cmdKeygen() error {
	key, err := secret.GenerateKey()
	if err != nil {
		return err
	}
	fmt.Println(secret.EncodeKey(key))
	return nil
}

func newLogger(level string) *slog.Logger {
	var lvl slog.Level
	switch strings.ToLower(level) {
	case "debug":
		lvl = slog.LevelDebug
	case "warn":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: lvl}))
}
