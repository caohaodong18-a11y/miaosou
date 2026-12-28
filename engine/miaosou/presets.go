package miaosou

import (
	_ "embed"
	"encoding/json"
	"sync"
)

//go:embed presets_channels.json
var embeddedPresetsJSON []byte

type embeddedPresetsFile struct {
	SchemaVersion int             `json:"schema_version"`
	Channels      []PresetChannel `json:"channels"`
}

var (
	presetsOnce   sync.Once
	cachedPresets []PresetChannel
)

// DefaultPresetChannels returns the verified, live-probed built-in public channel catalog.
func DefaultPresetChannels() []PresetChannel {
	presetsOnce.Do(func() {
		var parsed embeddedPresetsFile
		if err := json.Unmarshal(embeddedPresetsJSON, &parsed); err == nil && len(parsed.Channels) > 0 {
			cachedPresets = parsed.Channels
			return
		}
		cachedPresets = []PresetChannel{
			{Username: "tgsearchers7", Title: "资源宇宙7", Category: "video", Tier: 1},
			{Username: "Quark_Movies", Title: "夸克云盘影视", Category: "video", Tier: 1},
			{Username: "AppPie", Title: "AppPie", Category: "software", Tier: 1},
			{Username: "NsSwitchGame", Title: "Switch NS 游戏", Category: "games", Tier: 1},
		}
	})
	out := make([]PresetChannel, len(cachedPresets))
	copy(out, cachedPresets)
	return out
}

// DefaultConventionalChannelNames returns usernames of all non-adult preset channels ordered by Tier.
func DefaultConventionalChannelNames() []string {
	presets := DefaultPresetChannels()
	var t1, t2 []string
	for _, p := range presets {
		if p.IsAdult {
			continue
		}
		if p.Tier <= 1 {
			t1 = append(t1, p.Username)
		} else {
			t2 = append(t2, p.Username)
		}
	}
	return append(t1, t2...)
}

// DefaultAdultChannelNames returns usernames of all adult/niche preset channels ordered by Tier.
func DefaultAdultChannelNames() []string {
	presets := DefaultPresetChannels()
	var t1, t2 []string
	for _, p := range presets {
		if !p.IsAdult {
			continue
		}
		if p.Tier <= 1 {
			t1 = append(t1, p.Username)
		} else {
			t2 = append(t2, p.Username)
		}
	}
	return append(t1, t2...)
}

// ChannelLangMap returns a lowercase-username -> language code map ("zh", "en", "ja", "ru").
func ChannelLangMap() map[string]string {
	presets := DefaultPresetChannels()
	out := make(map[string]string, len(presets))
	for _, p := range presets {
		lang := p.Lang
		if lang == "" {
			lang = "zh"
		}
		out[normalizeChannelName(p.Username)] = lang
	}
	return out
}

// ChannelCategoryMap returns a lowercase-username -> primary category map.
func ChannelCategoryMap() map[string]string {
	presets := DefaultPresetChannels()
	out := make(map[string]string, len(presets))
	for _, p := range presets {
		cat := p.Category
		if cat == "" {
			cat = "general"
		}
		out[normalizeChannelName(p.Username)] = NormalizeCategory(cat)
	}
	return out
}

// ChannelPresetMap returns a lowercase-username -> PresetChannel map supporting multi-category routing.
func ChannelPresetMap() map[string]PresetChannel {
	presets := DefaultPresetChannels()
	out := make(map[string]PresetChannel, len(presets))
	for _, p := range presets {
		out[normalizeChannelName(p.Username)] = p
	}
	return out
}

// DefaultAdKeywords lists common gambling / scam / forced-join spam markers stripped automatically.
var DefaultAdKeywords = []string{
	"澳门新葡京",
	"威尼斯人",
	"皇冠体育",
	"开云体育",
	"亚博体育",
	"棋牌捕鱼",
	"注册送彩金",
	"首存送",
	"百家乐",
	"电子游艺",
	"私聊上分",
	"兼职日结",
	"代发广告",
	"广告合作联系",
	"必看防失联",
	"强关解锁",
}
