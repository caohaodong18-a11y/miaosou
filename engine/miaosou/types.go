package miaosou

import "time"

// SearchMode defines the primary channels of MiaoSou v2.0+:
//   - telegram: Telegram public channels + PanSou cloud-drive plugins
//   - torrents: Open multi-language torrent & vertical resource engines
//   - all:      Unified meta-search across both Telegram/Cloud and Open Engines with cross-channel folding
// Legacy values ("pan", "posts", "discover") remain accepted for backwards compatibility.
type SearchMode string

const (
	ModeTelegram SearchMode = "telegram"
	ModeTorrents SearchMode = "torrents"
	ModeAll      SearchMode = "all"
	// Legacy aliases
	ModePan      SearchMode = "pan"
	ModePosts    SearchMode = "posts"
	ModeDiscover SearchMode = "discover"
)

// NormalizeSearchMode maps legacy modes onto the canonical channels.
func NormalizeSearchMode(m SearchMode) SearchMode {
	switch m {
	case ModeAll:
		return ModeAll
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

// Canonical category identifiers (6 conventional + 5 adult sub-categories).
const (
	CatAll          = "all"
	CatSoftware     = "software"
	CatGames        = "games"
	CatVideo        = "video"
	CatBooks        = "books"
	CatAudio        = "audio"
	CatAdultAnime   = "adult_anime"
	CatAdultGames   = "adult_games"
	CatAdultManga   = "adult_manga"
	CatAdultJAV     = "adult_jav"
	CatAdultCosplay = "adult_cosplay"
)

// StreamRequest is the payload accepted by POST /api/v2/stream.
type StreamRequest struct {
	Keyword          string            `json:"kw"`
	Mode             SearchMode        `json:"mode"`
	Category         string            `json:"category,omitempty"`
	AdultMode        AdultMode         `json:"adult_mode"`
	Page             int               `json:"page,omitempty"`             // 1-based deep-digging page
	Cursors          map[string]string `json:"cursors,omitempty"`          // channel -> oldest msgId for &before=
	SeenIDs          []string          `json:"seen_ids,omitempty"`         // already-shown card IDs to exclude
	SeenURLs         []string          `json:"seen_urls,omitempty"`        // already-shown URLs to exclude
	StrictMatch      *bool             `json:"strict_match,omitempty"`     // default true: drop off-topic posts
	SortBy           string            `json:"sort_by,omitempty"`          // "relevance" | "newest" | "sources" | "seeders"
	Channels         []string          `json:"channels,omitempty"`         // active regular channels
	AdultChannels    []string          `json:"adult_channels,omitempty"`   // active adult channels
	PluginsEnabled   *bool             `json:"plugins_enabled,omitempty"`
	BlockedChannels  []string          `json:"blocked_channels,omitempty"`
	BlockedKeywords  []string          `json:"blocked_keywords,omitempty"`
	TGMirror         string            `json:"tg_mirror,omitempty"`
	ProxyURL         string            `json:"proxy_url,omitempty"`
	MaxPerChannel    int               `json:"max_per_channel,omitempty"`
	Languages        []string          `json:"languages,omitempty"`         // optional foreign search langs: ["en","ja","ru"]
	TranslateResults *bool             `json:"translate_results,omitempty"` // translate foreign cards back to Chinese (default true)
	Translator       *TranslatorConfig `json:"translator,omitempty"`
	SupportsPatch    bool              `json:"supports_patch,omitempty"` // if true, emit lightweight event: translate_patch instead of full batch re-emit
	BypassCache      bool              `json:"bypass_cache,omitempty"`   // force fresh upstream fetch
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
	SourceSite     string // human-readable badge: "Nyaa" | "Sukebei" | "FitGirl" | "SolidTorrents" | "Otomi" | "TG"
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
	Username    string   `json:"username"`
	Title       string   `json:"title"`
	Category    string   `json:"category"`             // primary category: "software"|"games"|"video"|"media"|"books"|"audio"|"adult_anime"|"adult_games"|"adult_manga"|"adult_jav"|"adult_cosplay"|"adult"
	Categories  []string `json:"categories,omitempty"` // optional multi-category tags (e.g. ["software","games"] or ["adult_games","adult_anime"])
	Lang        string   `json:"lang,omitempty"`
	IsAdult     bool     `json:"is_adult"`
	Tier        int      `json:"tier,omitempty"` // 1 = fast high-yield T1, 2 = extended deep T2
	Description string   `json:"description,omitempty"`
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

// SourceStat reports per-source telemetry for a single search run.
type SourceStat struct {
	Name      string `json:"name"`
	Kind      string `json:"kind"` // "open" | "tg" | "plugin"
	Hits      int    `json:"hits"`
	ElapsedMs int64  `json:"elapsed_ms"`
	Cached    bool   `json:"cached,omitempty"`
	Error     string `json:"error,omitempty"`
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

// CardTranslationPatch carries incremental Chinese translations for already-streamed cards.
type CardTranslationPatch struct {
	ID           string `json:"id"`
	TitleZh      string `json:"title_zh"`
	SnippetZh    string `json:"snippet_zh,omitempty"`
	TranslatedBy string `json:"translated_by"`
}

// TranslatePatchEvent is emitted over SSE as event: translate_patch.
type TranslatePatchEvent struct {
	Patches []CardTranslationPatch `json:"patches"`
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
	SourceStats       []SourceStat      `json:"source_stats,omitempty"`
}
