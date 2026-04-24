package httphandler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/domain"
	httphandler "github.com/farid/cmlabs-backend-crawler-freelance-test/internal/handler/http"
	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/router"
	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/types"
)

type fakeCrawler struct {
	mu           sync.Mutex
	result       domain.CrawlResult
	err          error
	calls        int
	lastOp       domain.CrawlOptions
	batchResults []domain.CrawlResult
	batchOpts    []domain.CrawlOptions
}

func (c *fakeCrawler) Run(ctx context.Context, opts domain.CrawlOptions) (domain.CrawlResult, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.calls++
	c.lastOp = opts
	return c.result, c.err
}

func (c *fakeCrawler) RunBatch(ctx context.Context, opts []domain.CrawlOptions) []domain.CrawlResult {
	c.mu.Lock()
	c.batchOpts = opts
	if c.batchResults != nil {
		out := c.batchResults
		c.mu.Unlock()
		return out
	}
	c.mu.Unlock()
	out := make([]domain.CrawlResult, len(opts))
	for i, o := range opts {
		out[i] = domain.CrawlResult{URL: o.URL, StatusCode: 200}
	}
	return out
}

type fakeBrowser struct {
	connected bool
}

func (b *fakeBrowser) IsConnected() bool { return b.connected }

func newRouterWith(crawler httphandler.CrawlRunner, browser httphandler.BrowserStatus) http.Handler {
	crawlH := httphandler.NewCrawlHandler(crawler, nil)
	healthH := httphandler.NewHealthHandler(browser, nil)
	return router.New(crawlH, healthH, nil)
}

func doJSON(router http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	var reader *bytes.Reader
	if body == nil {
		reader = bytes.NewReader(nil)
	} else {
		b, err := json.Marshal(body)
		Expect(err).ToNot(HaveOccurred())
		reader = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	router.ServeHTTP(rr, req)
	return rr
}

var _ = Describe("HTTP Handler", func() {
	var (
		crawler *fakeCrawler
		browser *fakeBrowser
		router  http.Handler
	)

	BeforeEach(func() {
		crawler = &fakeCrawler{
			result: domain.CrawlResult{
				URL:        "https://example.com",
				StatusCode: 200,
				DurationMs: 1234,
				Metadata:   domain.Metadata{Title: "Example"},
			},
		}
		browser = &fakeBrowser{connected: true}
		router = newRouterWith(crawler, browser)
	})

	Describe("POST /crawl", func() {
		It("returns 200 with CrawlResponse on success", func() {
			rr := doJSON(router, "POST", "/crawl", map[string]any{"url": "https://example.com"})
			Expect(rr.Code).To(Equal(http.StatusOK))

			var resp types.CrawlResponse
			Expect(json.Unmarshal(rr.Body.Bytes(), &resp)).To(Succeed())
			Expect(resp.URL).To(Equal("https://example.com"))
			Expect(resp.StatusCode).To(Equal(200))
			Expect(resp.Metadata.Title).To(Equal("Example"))
		})

		It("returns 400 when url is missing", func() {
			rr := doJSON(router, "POST", "/crawl", map[string]any{})
			Expect(rr.Code).To(Equal(http.StatusBadRequest))

			var err types.ErrorResponse
			Expect(json.Unmarshal(rr.Body.Bytes(), &err)).To(Succeed())
			Expect(err.Code).To(Equal("missing_url"))
		})

		It("returns 400 when depth is negative", func() {
			rr := doJSON(router, "POST", "/crawl", map[string]any{"url": "https://a", "depth": -1})
			Expect(rr.Code).To(Equal(http.StatusBadRequest))
		})

		It("returns 400 on invalid JSON", func() {
			req := httptest.NewRequest("POST", "/crawl", strings.NewReader("{not-json"))
			req.Header.Set("Content-Type", "application/json")
			rr := httptest.NewRecorder()
			router.ServeHTTP(rr, req)
			Expect(rr.Code).To(Equal(http.StatusBadRequest))
		})

		It("returns 403 when domain error is ErrBlockedByRobots", func() {
			crawler.err = domain.ErrBlockedByRobots
			rr := doJSON(router, "POST", "/crawl", map[string]any{"url": "https://example.com"})
			Expect(rr.Code).To(Equal(http.StatusForbidden))
		})

		It("returns 504 when domain error is ErrRenderTimeout", func() {
			crawler.err = domain.ErrRenderTimeout
			rr := doJSON(router, "POST", "/crawl", map[string]any{"url": "https://example.com"})
			Expect(rr.Code).To(Equal(http.StatusGatewayTimeout))
		})

		It("returns 503 when browser is unavailable", func() {
			crawler.err = domain.ErrBrowserUnavailable
			rr := doJSON(router, "POST", "/crawl", map[string]any{"url": "https://example.com"})
			Expect(rr.Code).To(Equal(http.StatusServiceUnavailable))
		})

		It("returns 400 for invalid URL", func() {
			crawler.err = domain.ErrInvalidURL
			rr := doJSON(router, "POST", "/crawl", map[string]any{"url": "bad"})
			Expect(rr.Code).To(Equal(http.StatusBadRequest))
		})

		It("maps ignore_robots=true to IgnoreRobots=true", func() {
			doJSON(router, "POST", "/crawl", map[string]any{"url": "https://example.com", "ignore_robots": true})
			Expect(crawler.lastOp.IgnoreRobots).To(BeTrue())
		})

		It("maps timeout_ms to duration", func() {
			doJSON(router, "POST", "/crawl", map[string]any{"url": "https://example.com", "timeout_ms": 5000})
			Expect(crawler.lastOp.Timeout).To(Equal(5 * time.Second))
		})
	})

	Describe("POST /crawl/batch", func() {
		It("returns 200 with array of results", func() {
			rr := doJSON(router, "POST", "/crawl/batch", map[string]any{
				"urls": []string{"https://a.com", "https://b.com"},
			})
			Expect(rr.Code).To(Equal(http.StatusOK))

			var resp []types.CrawlResponse
			Expect(json.Unmarshal(rr.Body.Bytes(), &resp)).To(Succeed())
			Expect(resp).To(HaveLen(2))
		})

		It("returns 200 with per-item errors on partial failure", func() {
			crawler.batchResults = []domain.CrawlResult{
				{URL: "https://a.com", StatusCode: 200},
				{URL: "https://b.com", Error: "render timeout"},
			}
			rr := doJSON(router, "POST", "/crawl/batch", map[string]any{
				"urls": []string{"https://a.com", "https://b.com"},
			})
			Expect(rr.Code).To(Equal(http.StatusOK))

			var resp []types.CrawlResponse
			Expect(json.Unmarshal(rr.Body.Bytes(), &resp)).To(Succeed())
			Expect(resp[0].Error).To(BeEmpty())
			Expect(resp[1].Error).To(Equal("render timeout"))
		})

		It("returns 400 when urls is empty", func() {
			rr := doJSON(router, "POST", "/crawl/batch", map[string]any{"urls": []string{}})
			Expect(rr.Code).To(Equal(http.StatusBadRequest))
		})
	})

	Describe("GET /health", func() {
		It("returns 200 when browser is connected", func() {
			rr := doJSON(router, "GET", "/health", nil)
			Expect(rr.Code).To(Equal(http.StatusOK))

			var resp types.HealthResponse
			Expect(json.Unmarshal(rr.Body.Bytes(), &resp)).To(Succeed())
			Expect(resp.Status).To(Equal("ok"))
			Expect(resp.Browser).To(Equal("connected"))
		})

		It("returns 503 when browser is disconnected", func() {
			browser.connected = false
			rr := doJSON(router, "GET", "/health", nil)
			Expect(rr.Code).To(Equal(http.StatusServiceUnavailable))
		})
	})

	Describe("middleware", func() {
		It("recovers from a panicking handler and returns 500", func() {
			r := newRouterWith(panicRunner{}, browser)
			rr := doJSON(r, "POST", "/crawl", map[string]any{"url": "https://example.com"})
			Expect(rr.Code).To(Equal(http.StatusInternalServerError))
		})
	})
})

type panicRunner struct{}

func (panicRunner) Run(ctx context.Context, opts domain.CrawlOptions) (domain.CrawlResult, error) {
	panic("boom")
}

func (panicRunner) RunBatch(ctx context.Context, opts []domain.CrawlOptions) []domain.CrawlResult {
	return nil
}
