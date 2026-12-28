package miaosou

import "time"

// SearchMode defines the three core search modes of MiaoSou.
type SearchMode string

const (
	ModePan      SearchMode = "pan"      // Cloud drive / magnet resources (TG channels + PanSou plugins)
	ModePosts    SearchMode = "posts"    // Raw Telegram public posts (software, direct links, discussions, images)
	ModeDiscover SearchMode = "discover" // Web discovery (Bing / DuckDuckGo / Yandex site:t.me/s/ + TGStat)
)

// AdultMode models the tri-state adult content toggle:
//   - off   (default): strictly conventional channels & plugins only
//   - mixed (1 tap):   conventional + adult/niche channels
//   - only  (2 taps):  adult/niche channels exclusively
type AdultMode string

const (
	AdultOff   AdultMode = "off"
	AdultMixed AdultMode = "mixed"
	AdultOnly  AdultMode = "only"
)

// StreamRequest is the payload accepted by POST /api/v2/stream.
type StreamRequest struct {
	Keyword         string     `json:"kw"`
	Mode            SearchMode `json:"mode"`
	AdultMode       AdultMode  `json:"adult_mode"`
	Channels        []string   `json:"channels,omitempty"`
	AdultChannels   []string   `json:"adult_channels,omitempty"`
	PluginsEnabled  *bool      `json:"plugins_enabled,omitempty"`
	BlockedChannels []string   `json:"blocked_channels,omitempty"`
	BlockedKeywords []string   `json:"blocked_keywords,omitempty"`
	TGMirror        string     `json:"tg_mirror,omitempty"`
	ProxyURL        string     `json:"proxy_url,omitempty"`
	MaxPerChannel   int        `json:"max_per_channel,omitempty"`
}

// ResourceLink represents a single deduplicated cloud/magnet/direct URL attached to a card.
type ResourceLink struct {
	Type     string    `json:"type"`
	URL      string    `json:"url"`
	Password string    `json:"password,omitempty"`
	Source   string    `json:"source,omitempty"`
	Channel  string    `json:"channel,omitempty"`
	PostURL  string    `json:"post_url,omitempty"`
	Datetime time.Time `json:"datetime,omitempty"`
}

// RawItem is a normalized item emitted by any upstream fetcher before folding.
type RawItem struct {
	Title          string
	Snippet        string
	Kind           string // "pan" | "post" | "channel" | "web"
	IsAdult        bool
	Channel        string
	Source         string // e.g. "tg:channel", "plugin:quarksoo", "discover:yandex"
	PostURL        string
	Links          []ResourceLink
	Images         []string
	Tags           []string
	Datetime       time.Time
	DiscoveredChan string // populated in discover mode for 1-tap "+ Add Source"
}

// FoldedCard is the folded UI card streamed to clients.
// Identical resources published across multiple channels collapse into one FoldedCard.
type FoldedCard struct {
	ID             string         `json:"id"`
	GroupKey       string         `json:"group_key"`
	Title          string         `json:"title"`
	Snippet        string         `json:"snippet,omitempty"`
	Kind           string         `json:"kind"` // "pan" | "post" | "channel" | "web"
	IsAdult        bool           `json:"is_adult"`
	PrimaryChannel string         `json:"primary_channel,omitempty"`
	Channels       []string       `json:"channels"`
	Sources        []string       `json:"sources"`
	SourceCount    int            `json:"source_count"`
	Links          []ResourceLink `json:"links"`
	CloudTypes     []string       `json:"cloud_types"`
	PostURL        string         `json:"post_url,omitempty"`
	Images         []string       `json:"images,omitempty"`
	Tags           []string       `json:"tags,omitempty"`
	Datetime       time.Time      `json:"datetime,omitempty"`
	Score          float64        `json:"score"`
	DiscoveredChan string         `json:"discovered_channel,omitempty"`
}

// PresetChannel describes a curated public Telegram channel source.
type PresetChannel struct {
	Username    string `json:"username"`
	Title       string `json:"title"`
	Category    string `json:"category"` // "media" | "software" | "books" | "general" | "adult"
	IsAdult     bool   `json:"is_adult"`
	Description string `json:"description,omitempty"`
}

// RuntimeConfig holds hot-reloadable network settings.
type RuntimeConfig struct {
	ProxyURL string `json:"proxy_url"`
	TGMirror string `json:"tg_mirror"`
}

// ProgressEvent is emitted over SSE as event: progress.
type ProgressEvent struct {
	Done      int    `json:"done"`
	Total     int    `json:"total"`
	Stage     string `json:"stage"`
	ElapsedMs int64  `json:"elapsed_ms"`
}

// BatchEvent is emitted over SSE as event: batch.
type BatchEvent struct {
	Stage string       `json:"stage"`
	Cards []FoldedCard `json:"cards"`
}

// DoneEvent is emitted over SSE as event: done.
type DoneEvent struct {
	TotalRaw    int   `json:"total_raw"`
	TotalFolded int   `json:"total_folded"`
	ElapsedMs   int64 `json:"elapsed_ms"`
	SourcesHit  int   `json:"sources_hit"`
}
