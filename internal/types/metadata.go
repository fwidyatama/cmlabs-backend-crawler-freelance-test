package types

type MetadataView struct {
	Title           string            `json:"title,omitempty"`
	MetaDescription string            `json:"meta_description,omitempty"`
	Canonical       string            `json:"canonical,omitempty"`
	H1              []string          `json:"h1,omitempty"`
	H2              []string          `json:"h2,omitempty"`
	OpenGraph       map[string]string `json:"open_graph,omitempty"`
	Robots          string            `json:"robots,omitempty"`
	Lang            string            `json:"lang,omitempty"`
	Timings         TimingsView       `json:"timings,omitempty"`
}

type TimingsView struct {
	TimeToFirstByteMs   int64 `json:"time_to_first_byte_ms,omitempty"`
	TimeToDOMLoadedMs   int64 `json:"time_to_dom_loaded_ms,omitempty"`
	TimeToNetworkIdleMs int64 `json:"time_to_network_idle_ms,omitempty"`
}
