package usecase_test

import (
	"context"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/domain"
	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/usecase"
)

var _ = Describe("CrawlUseCase", func() {
	var (
		renderer  *mockRenderer
		extractor *mockExtractor
		storage   *mockStorage
		robots    *mockRobots
		uc        *usecase.CrawlUseCase
		ctx       context.Context
	)

	BeforeEach(func() {
		renderer = &mockRenderer{
			html:   "<html><head><title>Test</title></head></html>",
			status: 200,
		}
		extractor = &mockExtractor{
			metadata: domain.Metadata{Title: "Test"},
			links:    []string{},
		}
		storage = &mockStorage{}
		robots = &mockRobots{allowed: true}
		uc = usecase.New(renderer, extractor, storage, robots, 3)
		ctx = context.Background()
	})

	Describe("URL normalization & validation", func() {
		It("prepends https:// when scheme missing", func() {
			result, err := uc.Run(ctx, domain.CrawlOptions{URL: "example.com"})
			Expect(err).ToNot(HaveOccurred())
			Expect(result.URL).To(Equal("https://example.com"))
		})

		It("rejects empty URL", func() {
			_, err := uc.Run(ctx, domain.CrawlOptions{URL: ""})
			Expect(err).To(MatchError(domain.ErrInvalidURL))
		})

		It("rejects whitespace-only URL", func() {
			_, err := uc.Run(ctx, domain.CrawlOptions{URL: "   "})
			Expect(err).To(MatchError(domain.ErrInvalidURL))
		})

		It("rejects non-http/https scheme", func() {
			_, err := uc.Run(ctx, domain.CrawlOptions{URL: "ftp://example.com"})
			Expect(err).To(MatchError(domain.ErrInvalidURL))
		})

		It("strips fragment", func() {
			result, err := uc.Run(ctx, domain.CrawlOptions{URL: "https://example.com/page#section"})
			Expect(err).ToNot(HaveOccurred())
			Expect(result.URL).ToNot(ContainSubstring("#"))
		})

		It("lowercases host", func() {
			result, err := uc.Run(ctx, domain.CrawlOptions{URL: "https://EXAMPLE.com/Path"})
			Expect(err).ToNot(HaveOccurred())
			Expect(result.URL).To(ContainSubstring("example.com"))
			Expect(result.URL).To(ContainSubstring("/Path"))
		})
	})

	Describe("robots.txt gate", func() {
		Context("when robots allows", func() {
			It("proceeds with render", func() {
				_, err := uc.Run(ctx, domain.CrawlOptions{URL: "https://example.com"})
				Expect(err).ToNot(HaveOccurred())
				Expect(renderer.calls).To(Equal(1))
			})
		})

		Context("when robots disallows", func() {
			It("returns ErrBlockedByRobots without rendering", func() {
				robots.allowed = false
				_, err := uc.Run(ctx, domain.CrawlOptions{URL: "https://example.com"})
				Expect(err).To(MatchError(domain.ErrBlockedByRobots))
				Expect(renderer.calls).To(BeZero())
				Expect(storage.saveCalls).To(BeZero())
			})
		})

		Context("when IgnoreRobots is true", func() {
			It("skips robots check entirely", func() {
				robots.allowed = false
				_, err := uc.Run(ctx, domain.CrawlOptions{URL: "https://example.com", IgnoreRobots: true})
				Expect(err).ToNot(HaveOccurred())
				Expect(robots.callCount).To(BeZero())
				Expect(renderer.calls).To(Equal(1))
			})
		})
	})

	Describe("happy path", func() {
		It("renders, extracts, and saves", func() {
			extractor.metadata = domain.Metadata{
				Title:           "Hello",
				MetaDescription: "World",
			}
			result, err := uc.Run(ctx, domain.CrawlOptions{URL: "https://example.com"})
			Expect(err).ToNot(HaveOccurred())
			Expect(result.StatusCode).To(Equal(200))
			Expect(result.Metadata.Title).To(Equal("Hello"))
			Expect(result.Metadata.MetaDescription).To(Equal("World"))
			Expect(result.HTML).To(ContainSubstring("<title>Test</title>"))
			Expect(storage.saveCalls).To(Equal(1))
		})

		It("copies timings from renderer to metadata", func() {
			renderer.timings = usecase.Timings{
				TimeToFirstByte:   120,
				TimeToDOMLoaded:   340,
				TimeToNetworkIdle: 560,
			}
			result, err := uc.Run(ctx, domain.CrawlOptions{URL: "https://example.com"})
			Expect(err).ToNot(HaveOccurred())
			Expect(result.Metadata.TimeToFirstByte).To(Equal(int64(120)))
			Expect(result.Metadata.TimeToDOMLoaded).To(Equal(int64(340)))
			Expect(result.Metadata.TimeToNetworkIdle).To(Equal(int64(560)))
		})

		It("passes through renderer warnings", func() {
			renderer.warnings = []string{domain.WarnNetworkIdleTimeout}
			result, err := uc.Run(ctx, domain.CrawlOptions{URL: "https://example.com"})
			Expect(err).ToNot(HaveOccurred())
			Expect(result.Warnings).To(ContainElement(domain.WarnNetworkIdleTimeout))
		})

		It("records redirect when final URL differs", func() {
			renderer.finalURL = "https://example.com/final"
			result, err := uc.Run(ctx, domain.CrawlOptions{URL: "https://example.com"})
			Expect(err).ToNot(HaveOccurred())
			Expect(result.URL).To(Equal("https://example.com/final"))
			Expect(result.RedirectedFrom).To(Equal("https://example.com"))
		})
	})

	Describe("canonical mismatch", func() {
		It("emits canonical_mismatch warning when differs from final URL", func() {
			extractor.metadata = domain.Metadata{Canonical: "https://example.com/canonical"}
			renderer.finalURL = "https://example.com/actual"
			result, err := uc.Run(ctx, domain.CrawlOptions{URL: "https://example.com/actual"})
			Expect(err).ToNot(HaveOccurred())
			Expect(result.Warnings).To(ContainElement(domain.WarnCanonicalMismatch))
		})

		It("does not emit when canonical matches", func() {
			extractor.metadata = domain.Metadata{Canonical: "https://example.com/page"}
			renderer.finalURL = "https://example.com/page"
			result, err := uc.Run(ctx, domain.CrawlOptions{URL: "https://example.com/page"})
			Expect(err).ToNot(HaveOccurred())
			Expect(result.Warnings).ToNot(ContainElement(domain.WarnCanonicalMismatch))
		})

		It("does not emit when canonical is empty", func() {
			extractor.metadata = domain.Metadata{Canonical: ""}
			result, err := uc.Run(ctx, domain.CrawlOptions{URL: "https://example.com"})
			Expect(err).ToNot(HaveOccurred())
			Expect(result.Warnings).ToNot(ContainElement(domain.WarnCanonicalMismatch))
		})
	})

	Describe("render failure", func() {
		It("returns error and does not save", func() {
			renderer.err = errMockRender
			_, err := uc.Run(ctx, domain.CrawlOptions{URL: "https://example.com"})
			Expect(err).To(MatchError(errMockRender))
			Expect(storage.saveCalls).To(BeZero())
		})
	})

	Describe("storage failure", func() {
		It("still returns result with warning (non-fatal)", func() {
			storage.saveErr = errMockRender
			result, err := uc.Run(ctx, domain.CrawlOptions{URL: "https://example.com"})
			Expect(err).ToNot(HaveOccurred())
			Expect(result.Warnings).To(ContainElement(ContainSubstring("storage_failed")))
		})
	})

	Describe("recursive crawl (depth > 0)", func() {
		BeforeEach(func() {
			extractor.urlToLinks = map[string][]string{
				"https://example.com":   {"https://example.com/a", "https://example.com/b"},
				"https://example.com/a": {"https://example.com/a1"},
				"https://example.com/b": {"https://example.com/b1"},
			}
			renderer.urlToHTML = map[string]string{
				"https://example.com":    "<html>seed</html>",
				"https://example.com/a":  "<html>a</html>",
				"https://example.com/b":  "<html>b</html>",
				"https://example.com/a1": "<html>a1</html>",
				"https://example.com/b1": "<html>b1</html>",
			}
		})

		It("follows links up to depth 1", func() {
			_, err := uc.Run(ctx, domain.CrawlOptions{URL: "https://example.com", Depth: 1, MaxPages: 50})
			Expect(err).ToNot(HaveOccurred())
			Expect(storage.saveCalls).To(Equal(3))
			Expect(storage.savedURLs).To(ConsistOf(
				"https://example.com",
				"https://example.com/a",
				"https://example.com/b",
			))
		})

		It("follows links up to depth 2", func() {
			_, err := uc.Run(ctx, domain.CrawlOptions{URL: "https://example.com", Depth: 2, MaxPages: 50})
			Expect(err).ToNot(HaveOccurred())
			Expect(storage.saveCalls).To(Equal(5))
		})

		It("deduplicates visited URLs", func() {
			extractor.urlToLinks["https://example.com/a"] = []string{"https://example.com", "https://example.com/b"}
			_, err := uc.Run(ctx, domain.CrawlOptions{URL: "https://example.com", Depth: 2, MaxPages: 50})
			Expect(err).ToNot(HaveOccurred())
			for _, u := range storage.savedURLs {
				count := 0
				for _, v := range storage.savedURLs {
					if v == u {
						count++
					}
				}
				Expect(count).To(Equal(1), "URL %q crawled %d times", u, count)
			}
		})

		It("respects MaxPages safety cap", func() {
			_, err := uc.Run(ctx, domain.CrawlOptions{URL: "https://example.com", Depth: 5, MaxPages: 3})
			Expect(err).ToNot(HaveOccurred())
			Expect(storage.saveCalls).To(BeNumerically("<=", 3))
		})
	})

	Describe("default options", func() {
		It("applies DefaultTimeout when unset", func() {
			opts := domain.CrawlOptions{URL: "https://example.com"}
			_, err := uc.Run(ctx, opts)
			Expect(err).ToNot(HaveOccurred())
		})

		It("respects explicit timeout", func() {
			renderer.delay = 20 * time.Millisecond
			_, err := uc.Run(ctx, domain.CrawlOptions{URL: "https://example.com", Timeout: 5 * time.Millisecond})
			Expect(err).To(HaveOccurred())
		})
	})
})

var _ = Describe("CrawlUseCase.RunBatch", func() {
	var (
		renderer  *mockRenderer
		extractor *mockExtractor
		storage   *mockStorage
		robots    *mockRobots
		uc        *usecase.CrawlUseCase
		ctx       context.Context
	)

	BeforeEach(func() {
		renderer = &mockRenderer{html: "<html></html>", status: 200}
		extractor = &mockExtractor{metadata: domain.Metadata{Title: "T"}}
		storage = &mockStorage{}
		robots = &mockRobots{allowed: true}
		uc = usecase.New(renderer, extractor, storage, robots, 3)
		ctx = context.Background()
	})

	It("handles empty input", func() {
		results := uc.RunBatch(ctx, nil)
		Expect(results).To(BeEmpty())
	})

	It("returns a result per input URL", func() {
		opts := []domain.CrawlOptions{
			{URL: "https://a.com"},
			{URL: "https://b.com"},
			{URL: "https://c.com"},
		}
		results := uc.RunBatch(ctx, opts)
		Expect(results).To(HaveLen(3))
		Expect(storage.saveCalls).To(Equal(3))
	})

	It("continues on partial failure", func() {
		renderer.urlToHTML = map[string]string{
			"https://a.com": "<html>a</html>",
			"https://c.com": "<html>c</html>",
		}
		opts := []domain.CrawlOptions{
			{URL: "https://a.com"},
			{URL: ""},
			{URL: "https://c.com"},
		}
		results := uc.RunBatch(ctx, opts)
		Expect(results).To(HaveLen(3))
		Expect(results[0].Error).To(BeEmpty())
		Expect(results[1].Error).ToNot(BeEmpty())
		Expect(results[2].Error).To(BeEmpty())
	})

	It("bounds concurrency by max", func() {
		renderer.delay = 30 * time.Millisecond
		uc = usecase.New(renderer, extractor, storage, robots, 2)

		opts := make([]domain.CrawlOptions, 6)
		for i := range opts {
			opts[i] = domain.CrawlOptions{
				URL:           "https://example.com/" + string(rune('a'+i)),
				}
		}
		uc.RunBatch(ctx, opts)

		Expect(renderer.peakConcurrent).To(BeNumerically("<=", int32(2)))
		Expect(renderer.peakConcurrent).To(BeNumerically(">", int32(0)))
	})

	It("aborts waiting requests on context cancel", func() {
		renderer.delay = 100 * time.Millisecond
		uc = usecase.New(renderer, extractor, storage, robots, 1)

		cctx, cancel := context.WithCancel(ctx)
		opts := make([]domain.CrawlOptions, 4)
		for i := range opts {
			opts[i] = domain.CrawlOptions{
				URL:           "https://example.com/" + string(rune('a'+i)),
				}
		}

		go func() {
			time.Sleep(20 * time.Millisecond)
			cancel()
		}()

		results := uc.RunBatch(cctx, opts)
		Expect(results).To(HaveLen(4))
	})

	It("defaults maxConcurrent when zero or negative", func() {
		uc1 := usecase.New(renderer, extractor, storage, robots, 0)
		Expect(uc1).ToNot(BeNil())
		uc2 := usecase.New(renderer, extractor, storage, robots, -5)
		Expect(uc2).ToNot(BeNil())
	})
})
