package domain

import "time"

const (
	DefaultTimeout        = 30 * time.Second
	DefaultMaxPages       = 50
	DefaultUserAgent      = "cmlabs-crawler-test/1.0"
	MaxResponseSize       = 10 * 1024 * 1024
	WarnNetworkIdleTimeout = "networkidle_timeout"
	WarnCanonicalMismatch  = "canonical_mismatch"
	WarnMetadataExtraction = "metadata_extraction_failed"
	WarnLinksExtraction    = "links_extraction_failed"
)

type CrawlOptions struct {
	URL          string
	Depth        int
	MaxPages     int
	Timeout      time.Duration
	IgnoreRobots bool
	UserAgent    string
}

func (o CrawlOptions) WithDefaults() CrawlOptions {
	if o.Timeout <= 0 {
		o.Timeout = DefaultTimeout
	}
	if o.MaxPages <= 0 {
		o.MaxPages = DefaultMaxPages
	}
	if o.UserAgent == "" {
		o.UserAgent = DefaultUserAgent
	}
	return o
}

type CrawlResult struct {
	URL            string
	RedirectedFrom string
	StatusCode     int
	HTML           string
	Metadata       Metadata
	Links          []string
	DurationMs     int64
	CrawledAt      time.Time
	Warnings       []string
	Error          string
}
