package httphandler

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/domain"
	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/response"
	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/types"
)

type CrawlRunner interface {
	Run(ctx context.Context, opts domain.CrawlOptions) (domain.CrawlResult, error)
	RunBatch(ctx context.Context, opts []domain.CrawlOptions) []domain.CrawlResult
}

type CrawlHandler struct {
	crawler CrawlRunner
	logger  *slog.Logger
}

func NewCrawlHandler(crawler CrawlRunner, logger *slog.Logger) *CrawlHandler {
	if logger == nil {
		logger = slog.Default()
	}
	return &CrawlHandler{crawler: crawler, logger: logger}
}

func (h *CrawlHandler) Crawl(w http.ResponseWriter, r *http.Request) {
	var req types.CrawlRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.URL == "" {
		response.Error(w, http.StatusBadRequest, "missing_url", "url is required")
		return
	}
	if req.Depth < 0 {
		response.Error(w, http.StatusBadRequest, "invalid_depth", "depth must be >= 0")
		return
	}

	result, err := h.crawler.Run(r.Context(), crawlRequestToOptions(req))
	if err != nil {
		status, code := mapErr(err)
		response.Error(w, status, code, err.Error())
		return
	}

	response.JSON(w, http.StatusOK, crawlResultToResponse(result, ""))
}

func (h *CrawlHandler) CrawlBatch(w http.ResponseWriter, r *http.Request) {
	var req types.CrawlBatchRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if len(req.URLs) == 0 {
		response.Error(w, http.StatusBadRequest, "missing_urls", "urls must not be empty")
		return
	}
	if req.Depth < 0 {
		response.Error(w, http.StatusBadRequest, "invalid_depth", "depth must be >= 0")
		return
	}

	opts := batchRequestToOptions(req)
	results := h.crawler.RunBatch(r.Context(), opts)

	responses := make([]types.CrawlResponse, len(results))
	for i, res := range results {
		responses[i] = crawlResultToResponse(res, "")
	}
	response.JSON(w, http.StatusOK, responses)
}

func crawlRequestToOptions(r types.CrawlRequest) domain.CrawlOptions {
	opts := domain.CrawlOptions{
		URL:          r.URL,
		Depth:        r.Depth,
		IgnoreRobots: r.IgnoreRobots,
	}
	if r.TimeoutMs > 0 {
		opts.Timeout = time.Duration(r.TimeoutMs) * time.Millisecond
	}
	return opts
}

func batchRequestToOptions(r types.CrawlBatchRequest) []domain.CrawlOptions {
	opts := make([]domain.CrawlOptions, 0, len(r.URLs))
	for _, u := range r.URLs {
		opts = append(opts, crawlRequestToOptions(types.CrawlRequest{
			URL:          u,
			Depth:        r.Depth,
			IgnoreRobots: r.IgnoreRobots,
			TimeoutMs:    r.TimeoutMs,
		}))
	}
	return opts
}

func crawlResultToResponse(result domain.CrawlResult, file string) types.CrawlResponse {
	return types.CrawlResponse{
		URL:            result.URL,
		RedirectedFrom: result.RedirectedFrom,
		File:           file,
		StatusCode:     result.StatusCode,
		DurationMs:     result.DurationMs,
		Metadata:       metadataToView(result.Metadata),
		Warnings:       result.Warnings,
		Error:          result.Error,
	}
}

func metadataToView(m domain.Metadata) types.MetadataView {
	return types.MetadataView{
		Title:           m.Title,
		MetaDescription: m.MetaDescription,
		Canonical:       m.Canonical,
		H1:              m.H1,
		H2:              m.H2,
		OpenGraph:       m.OpenGraph,
		Robots:          m.Robots,
		Lang:            m.Lang,
		Timings: types.TimingsView{
			TimeToFirstByteMs:   m.TimeToFirstByte,
			TimeToDOMLoadedMs:   m.TimeToDOMLoaded,
			TimeToNetworkIdleMs: m.TimeToNetworkIdle,
		},
	}
}
