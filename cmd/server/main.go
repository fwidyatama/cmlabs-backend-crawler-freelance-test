package main

import (
	"context"
	"errors"
	"log/slog"
	nethttp "net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/config"
	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/filestore"
	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/goquery"
	httphandler "github.com/farid/cmlabs-backend-crawler-freelance-test/internal/handler/http"
	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/playwright"
	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/robotstxt"
	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/router"
	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/usecase"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	cfg := config.Load()

	logger.Info("starting server",
		"port", cfg.Port,
		"output_dir", cfg.OutputDir,
		"max_concurrent", cfg.MaxConcurrent,
	)

	renderer, err := playwright.Launch()
	if err != nil {
		logger.Error("failed to launch playwright", "error", err)
		os.Exit(1)
	}
	defer func() {
		if err := renderer.Close(); err != nil {
			logger.Error("error closing renderer", "error", err)
		}
	}()

	extractor := goquery.New()
	storage := filestore.New(cfg.OutputDir)
	robotsChecker := robotstxt.New(nethttp.DefaultClient)

	crawlUC := usecase.New(renderer, extractor, storage, robotsChecker, cfg.MaxConcurrent)

	crawlHandler := httphandler.NewCrawlHandler(crawlUC, logger)
	healthHandler := httphandler.NewHealthHandler(renderer, logger)
	httpHandler := router.New(crawlHandler, healthHandler, logger)

	srv := &nethttp.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpHandler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverErr := make(chan error, 1)
	go func() {
		logger.Info("http server listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, nethttp.ErrServerClosed) {
			serverErr <- err
		}
	}()

	select {
	case err := <-serverErr:
		logger.Error("server error", "error", err)
		os.Exit(1)
	case <-ctx.Done():
		logger.Info("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("server shutdown error", "error", err)
	}
	logger.Info("server stopped")
}
