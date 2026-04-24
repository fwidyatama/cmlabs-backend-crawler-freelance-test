package filestore_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/domain"
	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/filestore"
)

var _ = Describe("Filestore Storage", func() {
	var (
		dir     string
		storage *filestore.Storage
		ctx     context.Context
	)

	BeforeEach(func() {
		dir = GinkgoT().TempDir()
		storage = filestore.New(dir)
		ctx = context.Background()
	})

	It("saves HTML content to disk", func() {
		result := domain.CrawlResult{
			URL:        "https://example.com/",
			StatusCode: 200,
			HTML:       "<html>hello</html>",
			CrawledAt:  time.Now(),
		}
		path, err := storage.Save(ctx, result)
		Expect(err).ToNot(HaveOccurred())
		Expect(path).To(HaveSuffix(".html"))

		content, err := os.ReadFile(path)
		Expect(err).ToNot(HaveOccurred())
		Expect(string(content)).To(Equal("<html>hello</html>"))
	})

	It("writes a JSON sidecar alongside the HTML", func() {
		result := domain.CrawlResult{
			URL:        "https://example.com/page",
			StatusCode: 200,
			HTML:       "<html></html>",
			CrawledAt:  time.Date(2026, 4, 24, 10, 0, 0, 0, time.UTC),
			DurationMs: 1234,
			Metadata:   domain.Metadata{Title: "Example"},
		}
		htmlPath, err := storage.Save(ctx, result)
		Expect(err).ToNot(HaveOccurred())

		jsonPath := htmlPath[:len(htmlPath)-len(".html")] + ".json"
		data, err := os.ReadFile(jsonPath)
		Expect(err).ToNot(HaveOccurred())

		var decoded map[string]any
		Expect(json.Unmarshal(data, &decoded)).To(Succeed())
		Expect(decoded["url"]).To(Equal("https://example.com/page"))
		Expect(decoded["status_code"]).To(BeEquivalentTo(200))
		Expect(decoded["duration_ms"]).To(BeEquivalentTo(1234))
	})

	It("uses hostname and slug for filename", func() {
		result := domain.CrawlResult{
			URL:       "https://example.com/about/team",
			HTML:      "<html/>",
			CrawledAt: time.Now(),
		}
		htmlPath, err := storage.Save(ctx, result)
		Expect(err).ToNot(HaveOccurred())
		Expect(filepath.Base(htmlPath)).To(Equal("example.com__about_team.html"))
	})

	It("uses 'index' when URL path is empty", func() {
		result := domain.CrawlResult{
			URL:       "https://example.com",
			HTML:      "<html/>",
			CrawledAt: time.Now(),
		}
		htmlPath, err := storage.Save(ctx, result)
		Expect(err).ToNot(HaveOccurred())
		Expect(filepath.Base(htmlPath)).To(Equal("example.com__index.html"))
	})

	It("sanitizes illegal filename characters", func() {
		result := domain.CrawlResult{
			URL:       "https://example.com/path with spaces/file?query=1&x=2",
			HTML:      "<html/>",
			CrawledAt: time.Now(),
		}
		htmlPath, err := storage.Save(ctx, result)
		Expect(err).ToNot(HaveOccurred())
		base := filepath.Base(htmlPath)
		Expect(base).ToNot(ContainSubstring(" "))
		Expect(base).ToNot(ContainSubstring("?"))
		Expect(base).ToNot(ContainSubstring("&"))
	})

	It("overwrites an existing file on subsequent save", func() {
		result := domain.CrawlResult{
			URL:       "https://example.com/",
			HTML:      "<html>v1</html>",
			CrawledAt: time.Now(),
		}
		_, err := storage.Save(ctx, result)
		Expect(err).ToNot(HaveOccurred())

		result.HTML = "<html>v2</html>"
		htmlPath, err := storage.Save(ctx, result)
		Expect(err).ToNot(HaveOccurred())

		content, _ := os.ReadFile(htmlPath)
		Expect(string(content)).To(Equal("<html>v2</html>"))
	})

	It("creates output dir if missing", func() {
		nested := filepath.Join(dir, "a", "b", "c")
		s := filestore.New(nested)
		_, err := s.Save(ctx, domain.CrawlResult{
			URL:       "https://example.com/",
			HTML:      "<html/>",
			CrawledAt: time.Now(),
		})
		Expect(err).ToNot(HaveOccurred())

		info, err := os.Stat(nested)
		Expect(err).ToNot(HaveOccurred())
		Expect(info.IsDir()).To(BeTrue())
	})

	It("returns error for invalid URL", func() {
		_, err := storage.Save(ctx, domain.CrawlResult{
			URL:       "not-a-url",
			HTML:      "<html/>",
			CrawledAt: time.Now(),
		})
		Expect(err).To(HaveOccurred())
	})
})
