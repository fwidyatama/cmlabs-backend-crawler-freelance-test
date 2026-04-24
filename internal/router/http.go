package router

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	httphandler "github.com/farid/cmlabs-backend-crawler-freelance-test/internal/handler/http"
	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/middleware"
)

func New(crawl *httphandler.CrawlHandler, health *httphandler.HealthHandler, logger *slog.Logger) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))
	r.Use(middleware.Logging(logger))

	r.Post("/crawl", crawl.Crawl)
	r.Post("/crawl/batch", crawl.CrawlBatch)
	r.Get("/health", health.Health)

	return r
}
