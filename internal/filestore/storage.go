package filestore

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/domain"
)

type Storage struct {
	baseDir string
}

func New(baseDir string) *Storage {
	return &Storage{baseDir: baseDir}
}

func (s *Storage) Save(ctx context.Context, result domain.CrawlResult) (string, error) {
	if err := os.MkdirAll(s.baseDir, 0o755); err != nil {
		return "", fmt.Errorf("create output dir: %w", err)
	}

	slug, err := slugify(result.URL)
	if err != nil {
		return "", err
	}

	htmlPath := filepath.Join(s.baseDir, slug+".html")
	jsonPath := filepath.Join(s.baseDir, slug+".json")

	if err := os.WriteFile(htmlPath, []byte(result.HTML), 0o644); err != nil {
		return "", fmt.Errorf("write html: %w", err)
	}

	meta := metadataSidecar{
		URL:            result.URL,
		RedirectedFrom: result.RedirectedFrom,
		StatusCode:     result.StatusCode,
		CrawledAt:      result.CrawledAt.UTC().Format("2006-01-02T15:04:05Z"),
		DurationMs:     result.DurationMs,
		Metadata:       result.Metadata,
		Links:          result.Links,
		Warnings:       result.Warnings,
	}

	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return "", fmt.Errorf("marshal metadata: %w", err)
	}
	if err := os.WriteFile(jsonPath, data, 0o644); err != nil {
		return "", fmt.Errorf("write metadata: %w", err)
	}

	return htmlPath, nil
}

type metadataSidecar struct {
	URL            string          `json:"url"`
	RedirectedFrom string          `json:"redirected_from,omitempty"`
	StatusCode     int             `json:"status_code"`
	CrawledAt      string          `json:"crawled_at"`
	DurationMs     int64           `json:"duration_ms"`
	Metadata       domain.Metadata `json:"metadata"`
	Links          []string        `json:"links,omitempty"`
	Warnings       []string        `json:"warnings,omitempty"`
}

var illegalFilenameChars = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

func slugify(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("invalid url for slug: %q", raw)
	}
	host := strings.ToLower(u.Host)
	pathPart := strings.Trim(u.Path, "/")
	if pathPart == "" {
		pathPart = "index"
	}
	pathPart = illegalFilenameChars.ReplaceAllString(pathPart, "_")
	if u.RawQuery != "" {
		pathPart += "_" + illegalFilenameChars.ReplaceAllString(u.RawQuery, "_")
	}
	return host + "__" + pathPart, nil
}
