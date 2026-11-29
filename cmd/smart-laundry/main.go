// Command smart-laundry runs the household wardrobe and laundry planner server.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Neiz-Kap/smart-laundry/internal/api"
	"github.com/Neiz-Kap/smart-laundry/internal/store"
	"github.com/Neiz-Kap/smart-laundry/internal/webui"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	if err := run(logger); err != nil {
		logger.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func run(logger *slog.Logger) error {
	addr := env("SL_ADDR", ":8080")
	dbPath := env("SL_DB_PATH", "./data/smart-laundry.db")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	st, err := store.Open(ctx, dbPath)
	if err != nil {
		return err
	}
	defer st.Close()
	logger.Info("database ready", "path", dbPath)

	secret, err := st.SessionSecret(ctx, os.Getenv("SL_SESSION_SECRET"))
	if err != nil {
		return err
	}

	srv := &api.Server{
		Logger:        logger,
		Store:         st,
		SessionSecret: secret,
		SecureCookie:  os.Getenv("SL_SECURE_COOKIE") == "true",
		UploadDir:     env("SL_UPLOAD_DIR", "./data/uploads"),
		Static:        webui.Handler(webui.FS()),
	}

	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("listening", "addr", addr)
		errCh <- httpSrv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return httpSrv.Shutdown(shutdownCtx)
}
