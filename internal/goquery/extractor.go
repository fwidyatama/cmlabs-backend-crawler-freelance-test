package goquery

import (
	"net/url"
	"strings"

	gq "github.com/PuerkitoBio/goquery"

	"github.com/farid/cmlabs-backend-crawler-freelance-test/internal/domain"
)

type Extractor struct{}

func New() *Extractor { return &Extractor{} }

func (e *Extractor) ExtractMetadata(html, baseURL string) (domain.Metadata, error) {
	doc, err := gq.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return domain.Metadata{}, err
	}

	meta := domain.Metadata{
		OpenGraph: map[string]string{},
	}

	meta.Title = strings.TrimSpace(doc.Find("head > title").First().Text())
	meta.Lang = strings.TrimSpace(doc.Find("html").First().AttrOr("lang", ""))

	doc.Find(`meta[name="description"]`).Each(func(_ int, s *gq.Selection) {
		if meta.MetaDescription == "" {
			meta.MetaDescription = strings.TrimSpace(s.AttrOr("content", ""))
		}
	})

	doc.Find(`link[rel="canonical"]`).Each(func(_ int, s *gq.Selection) {
		if meta.Canonical == "" {
			href := strings.TrimSpace(s.AttrOr("href", ""))
			meta.Canonical = resolveURL(href, baseURL)
		}
	})

	doc.Find(`meta[name="robots"]`).Each(func(_ int, s *gq.Selection) {
		if meta.Robots == "" {
			meta.Robots = strings.TrimSpace(s.AttrOr("content", ""))
		}
	})

	doc.Find("h1").Each(func(_ int, s *gq.Selection) {
		text := strings.TrimSpace(s.Text())
		if text != "" {
			meta.H1 = append(meta.H1, text)
		}
	})
	doc.Find("h2").Each(func(_ int, s *gq.Selection) {
		text := strings.TrimSpace(s.Text())
		if text != "" {
			meta.H2 = append(meta.H2, text)
		}
	})

	doc.Find(`meta[property^="og:"]`).Each(func(_ int, s *gq.Selection) {
		prop := strings.TrimSpace(s.AttrOr("property", ""))
		content := strings.TrimSpace(s.AttrOr("content", ""))
		if prop != "" && content != "" {
			meta.OpenGraph[prop] = content
		}
	})

	return meta, nil
}

func (e *Extractor) ExtractLinks(html, baseURL string, sameHostOnly bool) ([]string, error) {
	doc, err := gq.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, err
	}

	base, err := url.Parse(baseURL)
	if err != nil {
		return nil, err
	}

	seen := make(map[string]struct{})
	var links []string

	doc.Find("a[href]").Each(func(_ int, s *gq.Selection) {
		href := strings.TrimSpace(s.AttrOr("href", ""))
		if href == "" || strings.HasPrefix(href, "#") ||
			strings.HasPrefix(href, "mailto:") ||
			strings.HasPrefix(href, "tel:") ||
			strings.HasPrefix(href, "javascript:") {
			return
		}

		resolved, err := base.Parse(href)
		if err != nil {
			return
		}
		if resolved.Scheme != "http" && resolved.Scheme != "https" {
			return
		}
		resolved.Fragment = ""
		resolved.RawFragment = ""

		if sameHostOnly && !strings.EqualFold(resolved.Host, base.Host) {
			return
		}

		final := resolved.String()
		if _, ok := seen[final]; ok {
			return
		}
		seen[final] = struct{}{}
		links = append(links, final)
	})

	return links, nil
}

func resolveURL(href, baseURL string) string {
	if href == "" {
		return ""
	}
	base, err := url.Parse(baseURL)
	if err != nil {
		return href
	}
	resolved, err := base.Parse(href)
	if err != nil {
		return href
	}
	return resolved.String()
}

