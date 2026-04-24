package types

type CrawlRequest struct {
	URL          string `json:"url"`
	Depth        int    `json:"depth,omitempty"`
	IgnoreRobots bool   `json:"ignore_robots,omitempty"`
	TimeoutMs    int    `json:"timeout_ms,omitempty"`
}

type CrawlBatchRequest struct {
	URLs         []string `json:"urls"`
	Depth        int      `json:"depth,omitempty"`
	IgnoreRobots bool     `json:"ignore_robots,omitempty"`
	TimeoutMs    int      `json:"timeout_ms,omitempty"`
}

type CrawlResponse struct {
	URL            string       `json:"url"`
	RedirectedFrom string       `json:"redirected_from,omitempty"`
	File           string       `json:"file,omitempty"`
	StatusCode     int          `json:"status_code"`
	DurationMs     int64        `json:"duration_ms"`
	Metadata       MetadataView `json:"metadata,omitempty"`
	Warnings       []string     `json:"warnings,omitempty"`
	Error          string       `json:"error,omitempty"`
}
