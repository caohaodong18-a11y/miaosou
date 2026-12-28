package miaosou

import "time"

// SearchMode defines the two primary channels of MiaoSou v1.5+:
//   - telegram: Telegram public channels + PanSou cloud-drive plugins (strictly separated from torrents)
//   - torrents: Open multi-language torrent & vertical resource engines
// Legacy values ("pan", "posts", "discover") remain accepted for backwards compatibility.
type SearchMode string

const (
	ModeTelegram SearchMode = "telegram"
	ModeTorrents SearchMode = "torrents"
	// Legacy aliases
	ModePan      SearchMode = "pan"
	ModePosts    SearchMode = "posts"
	ModeDiscover SearchMode = "discover"
)

// NormalizeSearchMode maps legacy modes onto the two clean channels.
func NormalizeSearchMode(m SearchMode) SearchMode {
	switch m {
	case ModeTorrents, ModeDiscover:
		return ModeTorrents
	case ModeTelegram, ModePan, ModePosts, "":
		return ModeTelegram
	default:
		return ModeTelegram
	}
}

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
	Keyword         string            `json:"kw"`
	Mode            SearchMode        `json:"mode"`
	Category        string            `json:"category,omitempty"` // "all"|"software"|"games"|"video"|"books"|"audio"|"adult_anime"|"adult_games"|"adult_manga"|"adult_jav"|"adult_cosplay"
	AdultMode       AdultMode         `json:"adult_mode"`
	Page            int               `json:"page,omitempty"`             // 1-based deep-digging page
	Cursors         map[string]string `json:"cursors,omitempty"`          // channel -> oldest msgId for &before=
	SeenIDs         []string          `json:"seen_ids,omitempty"`         // already-shown card IDs to exclude
	SeenURLs        []string          `json:"seen_urls,omitempty"`        // already-shown URLs to exclude
	StrictMatch     *bool             `json:"strict_match,omitempty"`     // default true: drop off-topic posts
	SortBy          string            `json:"sort_by,omitempty"`          // "relevance" | "newest" | "sources"
	Channels        []string          `json:"channels,omitempty"`         // active regular channels
	AdultChannels   []string          `json:"adult_channels,omitempty"`   // active adult channels
	PluginsEnabled  *bool             `json:"plugins_enabled,omitempty"`
	BlockedChannels []string          `json:"blocked_channels,omitempty"`
	BlockedKeywords []string          `json:"blocked_keywords,omitempty"`
	TGMirror         string            `json:"tg_mirror,omitempty"`
	ProxyURL         string            `json:"proxy_url,omitempty"`
	MaxPerChannel    int               `json:"max_per_channel,omitempty"`
	Languages        []string          `json:"languages,omitempty"`         // optional foreign search langs: ["en","ja","ru"]
	TranslateResults *bool             `json:"translate_results,omitempty"` // translate foreign cards back to Chinese (default true)
	Translator       *TranslatorConfig `json:"translator,omitempty"`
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
	Source         string // e.g. "tg:channel", "plugin:quarksoo", "open:nyaa"
	SourceSite     string // human-readable badge: "Nyaa" | "Sukebei" | "FitGirl" | "1337x" | "GitHub" | "Rutor" | "TG"
	PostURL        string
	Links          []ResourceLink
	Images         []string
	Tags           []string
	Size           string
	Seeders        int
	Category       string
	Datetime       time.Time
	DiscoveredChan string // populated in discover mode for 1-tap "+ Add Source"
}

// FoldedCard is the folded UI card streamed to clients.
type FoldedCard struct {
	ID             string         `json:"id"`
	GroupKey       string         `json:"group_key"`
	Title          string         `json:"title"`
	TitleZh        string         `json:"title_zh,omitempty"`
	Snippet        string         `json:"snippet,omitempty"`
	SnippetZh      string         `json:"snippet_zh,omitempty"`
	TranslatedBy   string         `json:"translated_by,omitempty"` // "ai" | "free"
	Lang           string         `json:"lang,omitempty"`          // "zh" | "en" | "ja" | "ru"
	Kind           string         `json:"kind"`                    // "pan" | "post" | "channel" | "web"
	IsAdult        bool           `json:"is_adult"`
	PrimaryChannel string         `json:"primary_channel,omitempty"`
	SourceSite     string         `json:"source_site,omitempty"`
	Category       string         `json:"category,omitempty"`
	Size           string         `json:"size,omitempty"`
	Seeders        int            `json:"seeders,omitempty"`
	Badges         []string       `json:"badges,omitempty"`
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
	Category    string `json:"category"` // "media" | "software" | "games" | "books" | "general" | "adult"
	Lang        string `json:"lang,omitempty"`
	IsAdult     bool   `json:"is_adult"`
	Tier        int    `json:"tier,omitempty"` // 1 = fast high-yield T1, 2 = extended deep T2
	Description string `json:"description,omitempty"`
}

// ChannelHealth tracks runtime liveness for automatic dead-source demotion.
type ChannelHealth struct {
	Channel          string `json:"channel"`
	OkCount          int    `json:"ok_count"`
	FailCount        int    `json:"fail_count"`
	HitCount         int    `json:"hit_count"`
	ConsecutiveFails int    `json:"consecutive_fails"`
	LastError        string `json:"last_error,omitempty"`
	Healthy          bool   `json:"healthy"`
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
	Page              int               `json:"page"`
	TotalRaw          int               `json:"total_raw"`
	TotalFolded       int               `json:"total_folded"`
	SkippedSeen       int               `json:"skipped_seen"`
	ElapsedMs         int64             `json:"elapsed_ms"`
	SourcesHit        int               `json:"sources_hit"`
	HasMore           bool              `json:"has_more"`
	NextCursors       map[string]string `json:"next_cursors,omitempty"`
	TranslatedQueries map[string]string `json:"translated_queries,omitempty"`
}
