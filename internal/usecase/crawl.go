package usecase

import (
	"context"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/domain"
)

type RenderResult struct {
	HTML       string
	StatusCode int
	FinalURL   string
	Timings    Timings
	Warnings   []string
}

type Timings struct {
	TimeToFirstByte   int64
	TimeToDOMLoaded   int64
	TimeToNetworkIdle int64
}

type Renderer interface {
	Render(ctx context.Context, url, userAgent string) (*RenderResult, error)
}

type Extractor interface {
	ExtractMetadata(html, baseURL string) (domain.Metadata, error)
	ExtractLinks(html, baseURL string, sameHostOnly bool) ([]string, error)
}

type Storage interface {
	Save(ctx context.Context, result domain.CrawlResult) (filePath string, err error)
}

type RobotsChecker interface {
	Allowed(ctx context.Context, url, userAgent string) (bool, error)
}

const DefaultMaxConcurrent = 3

type CrawlUseCase struct {
	renderer      Renderer
	extractor     Extractor
	storage       Storage
	robots        RobotsChecker
	maxConcurrent int
}

func New(r Renderer, e Extractor, s Storage, rc RobotsChecker, maxConcurrent int) *CrawlUseCase {
	if maxConcurrent <= 0 {
		maxConcurrent = DefaultMaxConcurrent
	}
	return &CrawlUseCase{
		renderer:      r,
		extractor:     e,
		storage:       s,
		robots:        rc,
		maxConcurrent: maxConcurrent,
	}
}

func (u *CrawlUseCase) RunBatch(ctx context.Context, opts []domain.CrawlOptions) []domain.CrawlResult {
	results := make([]domain.CrawlResult, len(opts))
	if len(opts) == 0 {
		return results
	}

	sem := make(chan struct{}, u.maxConcurrent)
	var wg sync.WaitGroup

	for i, opt := range opts {
		wg.Add(1)
		go func(i int, opt domain.CrawlOptions) {
			defer wg.Done()

			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
				results[i] = domain.CrawlResult{URL: opt.URL, Error: ctx.Err().Error()}
				return
			}
			defer func() { <-sem }()

			if err := ctx.Err(); err != nil {
				results[i] = domain.CrawlResult{URL: opt.URL, Error: err.Error()}
				return
			}

			r, err := u.Run(ctx, opt)
			if err != nil && r.URL == "" {
				r.URL = opt.URL
				r.Error = err.Error()
			}
			results[i] = r
		}(i, opt)
	}

	wg.Wait()
	return results
}

func (u *CrawlUseCase) Run(ctx context.Context, opts domain.CrawlOptions) (domain.CrawlResult, error) {
	opts = opts.WithDefaults()

	normalized, err := NormalizeURL(opts.URL)
	if err != nil {
		return domain.CrawlResult{URL: opts.URL, Error: err.Error()}, err
	}
	opts.URL = normalized

	seed, err := u.crawlOne(ctx, opts)
	if err != nil {
		return seed, err
	}

	if opts.Depth > 0 {
		u.crawlChildren(ctx, seed, opts)
	}
	return seed, nil
}

func (u *CrawlUseCase) crawlOne(ctx context.Context, opts domain.CrawlOptions) (domain.CrawlResult, error) {
	if !opts.IgnoreRobots {
		allowed, rerr := u.robots.Allowed(ctx, opts.URL, opts.UserAgent)
		if rerr == nil && !allowed {
			return domain.CrawlResult{
				URL:       opts.URL,
				CrawledAt: time.Now().UTC(),
				Error:     domain.ErrBlockedByRobots.Error(),
			}, domain.ErrBlockedByRobots
		}
	}

	start := time.Now().UTC()

	renderCtx, cancel := context.WithTimeout(ctx, opts.Timeout)
	defer cancel()

	rr, err := u.renderer.Render(renderCtx, opts.URL, opts.UserAgent)
	if err != nil {
		return domain.CrawlResult{
			URL:        opts.URL,
			CrawledAt:  time.Now().UTC(),
			DurationMs: time.Now().UTC().Sub(start).Milliseconds(),
			Error:      err.Error(),
		}, err
	}

	finalURL := rr.FinalURL
	if finalURL == "" {
		finalURL = opts.URL
	}

	warnings := append([]string{}, rr.Warnings...)

	meta, metaErr := u.extractor.ExtractMetadata(rr.HTML, finalURL)
	if metaErr != nil {
		warnings = append(warnings, domain.WarnMetadataExtraction)
	}
	meta.TimeToFirstByte = rr.Timings.TimeToFirstByte
	meta.TimeToDOMLoaded = rr.Timings.TimeToDOMLoaded
	meta.TimeToNetworkIdle = rr.Timings.TimeToNetworkIdle

	links, linksErr := u.extractor.ExtractLinks(rr.HTML, finalURL, true)
	if linksErr != nil {
		warnings = append(warnings, domain.WarnLinksExtraction)
	}

	if meta.Canonical != "" && canonicalMismatches(finalURL, meta.Canonical) {
		warnings = append(warnings, domain.WarnCanonicalMismatch)
	}

	result := domain.CrawlResult{
		URL:        finalURL,
		StatusCode: rr.StatusCode,
		HTML:       rr.HTML,
		Metadata:   meta,
		Links:      links,
		DurationMs: time.Now().UTC().Sub(start).Milliseconds(),
		CrawledAt:  time.Now().UTC(),
		Warnings:   warnings,
	}
	if finalURL != opts.URL {
		result.RedirectedFrom = opts.URL
	}

	if _, serr := u.storage.Save(ctx, result); serr != nil {
		result.Warnings = append(result.Warnings, "storage_failed:"+serr.Error())
	}

	return result, nil
}

func (u *CrawlUseCase) crawlChildren(ctx context.Context, seed domain.CrawlResult, opts domain.CrawlOptions) {
	visited := map[string]struct{}{seed.URL: {}}
	queue := make([]queueItem, 0, len(seed.Links))
	for _, l := range seed.Links {
		queue = append(queue, queueItem{url: l, depth: 1})
	}

	pageBudget := opts.MaxPages - 1

	for len(queue) > 0 && pageBudget > 0 {
		if ctx.Err() != nil {
			return
		}
		item := queue[0]
		queue = queue[1:]

		if _, seen := visited[item.url]; seen {
			continue
		}
		visited[item.url] = struct{}{}

		childOpts := opts
		childOpts.URL = item.url
		childOpts.Depth = 0

		child, err := u.crawlOne(ctx, childOpts)
		pageBudget--
		if err != nil {
			continue
		}

		if item.depth < opts.Depth {
			for _, l := range child.Links {
				if _, seen := visited[l]; seen {
					continue
				}
				queue = append(queue, queueItem{url: l, depth: item.depth + 1})
			}
		}
	}
}

type queueItem struct {
	url   string
	depth int
}

func NormalizeURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", domain.ErrInvalidURL
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", domain.ErrInvalidURL
	}
	if u.Host == "" {
		return "", domain.ErrInvalidURL
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", domain.ErrInvalidURL
	}
	u.Fragment = ""
	u.RawFragment = ""
	u.Host = strings.ToLower(u.Host)
	return u.String(), nil
}

func canonicalMismatches(finalURL, canonical string) bool {
	a, aerr := NormalizeURL(finalURL)
	b, berr := NormalizeURL(canonical)
	if aerr != nil || berr != nil {
		return false
	}
	return !strings.EqualFold(a, b)
}
