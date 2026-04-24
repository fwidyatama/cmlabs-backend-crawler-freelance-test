package usecase_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/domain"
	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/usecase"
)

type mockRenderer struct {
	mu              sync.Mutex
	html            string
	status          int
	finalURL        string
	err             error
	timings         usecase.Timings
	warnings        []string
	delay           time.Duration
	concurrentCount int32
	peakConcurrent  int32
	calls           int
	urlToHTML       map[string]string
}

func (m *mockRenderer) Render(ctx context.Context, url, ua string) (*usecase.RenderResult, error) {
	cur := atomic.AddInt32(&m.concurrentCount, 1)
	defer atomic.AddInt32(&m.concurrentCount, -1)
	for {
		peak := atomic.LoadInt32(&m.peakConcurrent)
		if cur <= peak || atomic.CompareAndSwapInt32(&m.peakConcurrent, peak, cur) {
			break
		}
	}

	m.mu.Lock()
	m.calls++
	m.mu.Unlock()

	if m.delay > 0 {
		select {
		case <-time.After(m.delay):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}

	if m.err != nil {
		return nil, m.err
	}

	html := m.html
	final := m.finalURL
	if final == "" {
		final = url
	}
	if v, ok := m.urlToHTML[url]; ok {
		html = v
	}

	return &usecase.RenderResult{
		HTML:       html,
		StatusCode: m.status,
		FinalURL:   final,
		Timings:    m.timings,
		Warnings:   m.warnings,
	}, nil
}

type mockExtractor struct {
	mu              sync.Mutex
	metadata        domain.Metadata
	links           []string
	metadataErr     error
	linksErr        error
	extractMetaHits int
	extractLinkHits int
	urlToLinks      map[string][]string
}

func (m *mockExtractor) ExtractMetadata(html, baseURL string) (domain.Metadata, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.extractMetaHits++
	return m.metadata, m.metadataErr
}

func (m *mockExtractor) ExtractLinks(html, baseURL string, sameHostOnly bool) ([]string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.extractLinkHits++
	if m.urlToLinks != nil {
		if v, ok := m.urlToLinks[baseURL]; ok {
			return v, m.linksErr
		}
	}
	return m.links, m.linksErr
}

type mockStorage struct {
	mu         sync.Mutex
	saveCalls  int
	saveErr    error
	savedPaths []string
	savedURLs  []string
}

func (m *mockStorage) Save(ctx context.Context, result domain.CrawlResult) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.saveCalls++
	m.savedURLs = append(m.savedURLs, result.URL)
	path := "output/" + result.URL + ".html"
	m.savedPaths = append(m.savedPaths, path)
	return path, m.saveErr
}

type mockRobots struct {
	mu         sync.Mutex
	allowed    bool
	err        error
	callCount  int
	disallowed map[string]bool
}

func (m *mockRobots) Allowed(ctx context.Context, url, ua string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.callCount++
	if m.err != nil {
		return false, m.err
	}
	if m.disallowed != nil {
		if m.disallowed[url] {
			return false, nil
		}
		return true, nil
	}
	return m.allowed, nil
}

var errMockRender = errors.New("mock render error")
