// Command trypost serves the TryPost application: the original Vue/Inertia
// frontend with a Go backend.
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/neurorune/trypost-go/internal/app"
	"github.com/neurorune/trypost-go/web"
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
	command := "serve"
	if len(args) > 0 {
		command = args[0]
	}
	switch command {
	case "serve":
		return cmdServe()
	case "version", "-v", "--version":
		fmt.Println(version)
		return nil
	case "help", "-h", "--help":
		usage()
		return nil
	default:
		usage()
		return fmt.Errorf("unknown command %q", command)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `trypost - social media scheduler

Usage:
  trypost serve            run the web application
  trypost version

Environment:
  TRYPOST_ADDR             listen address (default :8080)
  TRYPOST_PUBLIC_URL       externally reachable origin
  TRYPOST_DB               postgres|mariadb|sqlite (default sqlite)
  TRYPOST_DATABASE_URL     driver DSN
  TRYPOST_DATA_DIR         data directory (default "data")
  TRYPOST_MEDIA_DIR        media directory (default DATA_DIR/media)
  TRYPOST_ADMIN_NAME       first admin name
  TRYPOST_ADMIN_EMAIL      first admin email
  TRYPOST_ADMIN_PASSWORD   first admin password
`)
}

func cmdServe() error {
	cfg, err := app.Load()
	if err != nil {
		return err
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))

	public, err := fs.Sub(web.FS, "public")
	if err != nil {
		return err
	}
	srv, err := app.New(cfg, public, log)
	if err != nil {
		return err
	}
	defer srv.Close()

	httpSrv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           srv,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      120 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv.StartPublishing(ctx)

	errCh := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", cfg.Addr, "db", cfg.DBDriver, "version", version)
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()
	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}
	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	return httpSrv.Shutdown(shutdownCtx)
}
