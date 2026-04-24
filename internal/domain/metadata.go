package domain

type Metadata struct {
	Title             string            `json:"title,omitempty"`
	MetaDescription   string            `json:"meta_description,omitempty"`
	Canonical         string            `json:"canonical,omitempty"`
	H1                []string          `json:"h1,omitempty"`
	H2                []string          `json:"h2,omitempty"`
	OpenGraph         map[string]string `json:"open_graph,omitempty"`
	Robots            string            `json:"robots,omitempty"`
	Lang              string            `json:"lang,omitempty"`
	TimeToFirstByte   int64             `json:"time_to_first_byte_ms,omitempty"`
	TimeToDOMLoaded   int64             `json:"time_to_dom_loaded_ms,omitempty"`
	TimeToNetworkIdle int64             `json:"time_to_network_idle_ms,omitempty"`
}
