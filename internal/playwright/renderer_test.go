//go:build integration

package playwright_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/domain"
	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/playwright"
)

var _ = Describe("Playwright Renderer (integration)", Ordered, func() {
	var renderer *playwright.Renderer

	BeforeAll(func() {
		r, err := playwright.Launch()
		Expect(err).ToNot(HaveOccurred())
		renderer = r
	})

	AfterAll(func() {
		if renderer != nil {
			_ = renderer.Close()
		}
	})

	It("renders a static HTML page", func(ctx SpecContext) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`<!DOCTYPE html><html><head><title>Static</title></head><body><h1>Hello</h1></body></html>`))
		}))
		defer server.Close()

		result, err := renderer.Render(ctx, server.URL, "cmlabs-crawler-test/1.0")
		Expect(err).ToNot(HaveOccurred())
		Expect(result.StatusCode).To(Equal(200))
		Expect(result.HTML).To(ContainSubstring("<title>Static</title>"))
		Expect(result.HTML).To(ContainSubstring("<h1>Hello</h1>"))
	}, SpecTimeout(30*time.Second))

	It("renders JS-populated content after network idle", func(ctx SpecContext) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`<!DOCTYPE html><html><body>
				<div id="root"></div>
				<script>
					setTimeout(function() {
						document.getElementById("root").innerHTML = "<p>js-rendered</p>";
					}, 50);
				</script>
			</body></html>`))
		}))
		defer server.Close()

		result, err := renderer.Render(ctx, server.URL, "cmlabs-crawler-test/1.0")
		Expect(err).ToNot(HaveOccurred())
		Expect(result.HTML).To(ContainSubstring("js-rendered"))
	}, SpecTimeout(30*time.Second))

	It("captures non-200 status", func(ctx SpecContext) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte("<html><body>not found</body></html>"))
		}))
		defer server.Close()

		result, err := renderer.Render(ctx, server.URL, "cmlabs-crawler-test/1.0")
		Expect(err).ToNot(HaveOccurred())
		Expect(result.StatusCode).To(Equal(404))
	}, SpecTimeout(30*time.Second))

	It("returns ErrRenderTimeout when context is cancelled early", func() {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(3 * time.Second)
			_, _ = w.Write([]byte("<html/>"))
		}))
		defer server.Close()

		ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
		defer cancel()

		_, err := renderer.Render(ctx, server.URL, "cmlabs-crawler-test/1.0")
		Expect(err).To(MatchError(domain.ErrRenderTimeout))
	})
})
