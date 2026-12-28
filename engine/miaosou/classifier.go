package miaosou

import (
	"regexp"
	"strings"
)

// ParsedQuery represents a structured user query with inline operators stripped cleanly:
//   - "-word" excludes items containing "word"
//   - "site:nyaa" restricts matching/dispatching to that source site or channel
type ParsedQuery struct {
	Raw          string
	CleanQuery   string
	IncludeTerms []string
	ExcludeTerms []string
	SiteFilters  []string
	IsJAVCode    bool
	IsDLsiteCode bool
}

var (
	reQueryJAVCode    = regexp.MustCompile(`(?i)\b(FC2-PPV-\d{5,8}|[A-Z]{2,6}-\d{3,5})\b`)
	reQueryDLsiteCode = regexp.MustCompile(`(?i)\b(RJ\d{6,8}|VJ\d{6,8}|BJ\d{6,8})\b`)

	// Strong format / content classification signals
	reSigSoftStrong = regexp.MustCompile(`(?i)(\.(apk|apks|xapk|ipa|exe|msi|dmg|pkg|deb|rpm|appimage)\b|\b(mod\s*apk|cracked|crack|keygen|patch(ed)?|portable|repack|pre-?activated|activated|full\s*version|pro\s*unlocked|vip\s*unlocked|revanced|magisk|lsposed|xposed|adguard|photoshop|illustrator|premiere|acrobat|autocad|office\s*20\d\d|winrar|idm|clash|v2ray|sing-?box|nekobox|mihomo|flclash)\b|破解版|去广告|解锁版|绿色版|便携版|直装版|激活工具|注册机|安卓软件|电脑软件|效率工具|插件|模块)`)
	reSigSoftWeak   = regexp.MustCompile(`(?i)(\b(v\d+\.\d+(\.\d+)?|x64|x86|arm64|win64|macos|android|windows|linux|software|app|tool|utility|driver|plugin|extension|apk)\b|软件|工具|客户端|安装包)`)

	reSigGamesStrong = regexp.MustCompile(`(?i)(\b(fitgirl|dodi|elamigos|steamrip|rune|tenoke|empress|codex|skidrow|plaza|gog|switch\s*(nsp|xci|nsz)|ps4\s*fpkg|ps5\s*pkg|pc\s*game|steam\s*rip|dlc|all\s*dlcs|repack\s*by)\b|单机游戏|免安装中文版|学习版|整合版|修改器|主机游戏|switch游戏|ns游戏)`)
	reSigGamesWeak   = regexp.MustCompile(`(?i)(\b(nsp|xci|nsz|fpkg|game|gamer|steam|epic|xbox|playstation|rpg|fps|arpg|sandbox|mod\s*menu)\b|游戏|手游|端游|联机版)`)

	reSigVideoStrong = regexp.MustCompile(`(?i)(\bS\d{2}E\d{2}\b|第\d{1,3}[集话話]|全\d{1,3}[集话話]|\b(bluray|blu-?ray|remux|web-?dl|webrip|bdrip|dvdrip|hdtv|hevc|x265|x264|10bit|hdr10|dolby\s*vision|atmos|2160p|1080p|720p)\b|双语字幕|中文字幕|国语中字|粤语中字|短剧全集|电影合集|电视剧|纪录片|蓝光原盘|番剧|新番|剧场版)`)
	reSigVideoWeak   = regexp.MustCompile(`(?i)(\b(movie|film|series|season|episode|anime|ova|oad|mp4|mkv|4k)\b|电影|影视|动漫|动画|美剧|日剧|韩剧|综艺)`)

	// File-extension hard signals (never let .pdf/.epub leak into games/software)
	reExtBook = regexp.MustCompile(`(?i)\.(pdf|epub|mobi|azw3|djvu|cbz|cbr)(\b|$)`)
	reSigBooksStrong = regexp.MustCompile(`(?i)(\.(epub|mobi|azw3|djvu|cbz|cbr|pdf)\b|\b(ebook|e-?book|audiobook|light\s*novel|magazine|textbook|o'reilly|manning|packt)\b|电子书|实体书|扫描版|精校版|全本小说|轻小说|漫画全集|教材|pdf合集|kindle)`)
	reSigBooksWeak   = regexp.MustCompile(`(?i)(\b(epub|mobi|pdf|book|novel|manga|comic|manhwa)\b|图书|书籍|小说|漫画|杂志)`)

	reSigAudioStrong = regexp.MustCompile(`(?i)(\.(flac|ape|dsf|dff|wav|alac|mp3|aac|ogg)\b|\b(flac|hi-?res|24bit|dsd\d*|sacd|lossless|ost|soundtrack|discography|320kbps|album)\b|无损音乐|无损专辑|母带|原声带|有声书|播客|歌单|高品质音乐)`)
	reSigAudioWeak   = regexp.MustCompile(`(?i)(\b(music|audio|mp3|vinyl|cdrip|asmr)\b|音乐|歌曲|专辑|音频)`)

	// Adult sub-category strong signals
	reSigAdultGeneral = regexp.MustCompile(`(?i)(\b(18\+|nsfw|xxx|porn|hentai|eroge|galgame|jav|fc2-?ppv|uncensored|av\s*idol|onlyfans|pornhwa|doujinshi|f95zone|r18|r-18|ecchi|lewd|h-?game|nukige)\b|成人|里番|黄油|绅士游戏|本子|同人志|无修正|无码|步兵|骑兵|色色|福利姬|写真集|工口|拔作|涩图|萝莉岛|社保)`)

	reSigAdultGames = regexp.MustCompile(`(?i)(\b(rj\d{6,8}|vj\d{6,8}|f95zone|f95|eroge|galgame|nukige|h-?game|rpgm|rpg\s*maker|ren'?py|wolf\s*rpg|unity\s*(nsfw|18\+)|koikatsu|honey\s*select|illusion|slg\s*18\+|visual\s*novel|otomi-?games|ryuugames|dlsite|itch\.io)\b|黄油|绅士游戏|成人游戏|拔作|汉化rpg|同人游戏|小黄油|步兵游戏|工口游戏|机翻汉化|精翻汉化|社保游戏|生肉游戏)`)
	reSigAdultJAV   = regexp.MustCompile(`(?i)(\b(fc2-?ppv-?\d{5,8}|ssis-\d{3,4}|sone-\d{3,4}|ipx-\d{3,4}|ipzz-\d{3,4}|abw-\d{3,4}|abp-\d{3,4}|midv-\d{3,4}|mide-\d{3,4}|pred-\d{3,4}|jul-\d{3,4}|juy-\d{3,4}|jur-\d{3,4}|snis-\d{3,4}|stars-\d{3,4}|ebod-\d{3,4}|ebwh-\d{3,4}|cawd-\d{3,4}|dass-\d{3,4}|meyd-\d{3,4}|miab-\d{3,4}|miaa-\d{3,4}|pppd-\d{3,4}|pppe-\d{3,4}|heyzo-\d{4}|carib(beancom)?|1pondo|tokyo-?hot|jav|javhd|javdb|javbus|javguru)\b|无码破解|流出|步兵|骑兵|有码|中出|女优|番号|国产自拍|麻豆|91大神|糖心|玩偶姐姐)`)
	reSigAdultAnime = regexp.MustCompile(`(?i)(\b(hentai|3d\s*hentai|sfm|blender\s*nsfw|mmd\s*r18|r18\s*mmd|iwara|rule34\s*video|h-?anime|ova\s*hentai|uncensored\s*hentai|pink\s*pineapple|bunnywalker|poro|queen\s*bee|t-?rex)\b|里番|3d同人|3d区|3d动画|同人动画|无修里番|里番合集|h动漫|本子动画)`)
	reSigAdultManga = regexp.MustCompile(`(?i)(\b(doujinshi|doujin|pornhwa|manhwa\s*18\+|webtoon\s*18\+|h-?manga|hentai\s*manga|ecchi\s*manga|fakku|nhentai|e-?hentai|c10\d|comiket|tankoubon|cg\s*set|artist\s*cg)\b|本子|同人志|同人誌|成年コミック|エロ漫画|同人本|韩漫|里漫|工口漫画|全彩漫画|无修漫画|汉化本子|cg包|cg集|画集|插画集)`)
	reSigAdultCos   = regexp.MustCompile(`(?i)(\b(cosplay|gravure|onlyfans|fansly|patreon\s*nsfw|photobook|photo\s*set|lewd\s*cosplay|nsfw\s*cosplay|sexy\s*photos|fantia|gumroad\s*cos)\b|写真|福利姬|cos图包|coser|套图|私房|微密圈|秀人网|森萝财团|蠢沫沫|咬一口兔娘|唯安|黑丝|足控图包)`)
)

// NormalizeCategory canonicalizes legacy or alias category strings.
func NormalizeCategory(cat string) string {
	switch strings.ToLower(strings.TrimSpace(cat)) {
	case "", "all":
		return CatAll
	case "software", "soft", "apps", "app", "pc", "crack", "apk":
		return CatSoftware
	case "games", "game":
		return CatGames
	case "video", "media", "movie", "movies", "tv", "anime":
		return CatVideo
	case "books", "book", "ebook", "ebooks", "manga", "comic":
		return CatBooks
	case "audio", "music", "flac":
		return CatAudio
	case "adult_anime", "hentai":
		return CatAdultAnime
	case "adult_games", "eroge", "galgame":
		return CatAdultGames
	case "adult_manga", "doujin", "doujinshi":
		return CatAdultManga
	case "adult_jav", "jav", "av":
		return CatAdultJAV
	case "adult_cosplay", "cosplay", "gravure":
		return CatAdultCosplay
	case "adult":
		return "adult"
	default:
		return strings.ToLower(strings.TrimSpace(cat))
	}
}

// IsAdultCategory returns true for any adult category or sub-category.
func IsAdultCategory(cat string) bool {
	c := NormalizeCategory(cat)
	return c == "adult" || strings.HasPrefix(c, "adult_")
}

// ParseSearchQuery extracts clean keywords, "-exclude" negation terms, and "site:xxx" filters.
func ParseSearchQuery(raw string) ParsedQuery {
	pq := ParsedQuery{Raw: strings.TrimSpace(raw)}
	if pq.Raw == "" {
		return pq
	}
	parts := strings.Fields(pq.Raw)
	var clean []string
	for _, p := range parts {
		if len(p) >= 2 && strings.HasPrefix(p, "-") {
			ex := strings.ToLower(strings.TrimSpace(p[1:]))
			if ex != "" {
				pq.ExcludeTerms = append(pq.ExcludeTerms, ex)
				continue
			}
		}
		if strings.HasPrefix(strings.ToLower(p), "site:") && len(p) > 5 {
			sf := strings.ToLower(strings.TrimSpace(p[5:]))
			if sf != "" {
				pq.SiteFilters = append(pq.SiteFilters, sf)
				continue
			}
		}
		clean = append(clean, p)
	}
	pq.CleanQuery = strings.Join(clean, " ")
	for _, t := range clean {
		lt := strings.ToLower(t)
		if lt != "" {
			pq.IncludeTerms = append(pq.IncludeTerms, lt)
		}
	}
	pq.IsJAVCode = reQueryJAVCode.MatchString(pq.CleanQuery)
	pq.IsDLsiteCode = reQueryDLsiteCode.MatchString(pq.CleanQuery)
	return pq
}

// ClassificationResult holds the inferred category, adult flag, and confidence [0,1].
type ClassificationResult struct {
	Category   string
	IsAdult    bool
	Confidence float64
}

// ClassifyItem infers the canonical category & adult flag from source priors + title/snippet/tags signals.
func ClassifyItem(item RawItem) ClassificationResult {
	blob := item.Title + "\n" + truncateRunes(item.Snippet, 220) + "\n" + strings.Join(item.Tags, " ")
	srcLower := strings.ToLower(item.Source + " " + item.SourceSite)

	scores := map[string]float64{
		CatSoftware:     0,
		CatGames:        0,
		CatVideo:        0,
		CatBooks:        0,
		CatAudio:        0,
		CatAdultAnime:   0,
		CatAdultGames:   0,
		CatAdultManga:   0,
		CatAdultJAV:     0,
		CatAdultCosplay: 0,
	}

	isAdult := item.IsAdult

	// 1. Source prior signals (high precision)
	switch {
	case strings.Contains(srcLower, "otomi") || strings.Contains(srcLower, "ryuugames") || strings.Contains(srcLower, "itch_nsfw") || strings.Contains(srcLower, "itch.io") || strings.Contains(srcLower, "fap-nation") || strings.Contains(srcLower, "dikgames") || strings.Contains(srcLower, "hgamefree"):
		scores[CatAdultGames] += 6.0
		isAdult = true
	case strings.Contains(srcLower, "javdb") || strings.Contains(srcLower, "javguru") || strings.Contains(srcLower, "jav.guru"):
		scores[CatAdultJAV] += 6.0
		isAdult = true
	case strings.Contains(srcLower, "nhentai"):
		scores[CatAdultManga] += 6.0
		isAdult = true
	case strings.Contains(srcLower, "rule34video"):
		scores[CatAdultAnime] += 6.0
		isAdult = true
	case strings.Contains(srcLower, "coomer") || strings.Contains(srcLower, "cosplaytele"):
		scores[CatAdultCosplay] += 6.0
		isAdult = true
	case strings.Contains(srcLower, "kemono"):
		isAdult = true
		if c := NormalizeCategory(item.Category); IsAdultCategory(c) && c != "adult" {
			scores[c] += 4.5
		}
	case strings.Contains(srcLower, "sukebei"):
		isAdult = true
		if c := NormalizeCategory(item.Category); IsAdultCategory(c) && c != "adult" {
			scores[c] += 4.5
		}
	case strings.Contains(srcLower, "liteapks") || strings.Contains(srcLower, "apkvision") || strings.Contains(srcLower, "getintopc") || strings.Contains(srcLower, "fdroid") || strings.Contains(srcLower, "github"):
		scores[CatSoftware] += 4.5
	case strings.Contains(srcLower, "fitgirl") || strings.Contains(srcLower, "dodi") || strings.Contains(srcLower, "steamrip") || strings.Contains(srcLower, "nsgame"):
		scores[CatGames] += 5.0
	case strings.Contains(srcLower, "mikan"):
		scores[CatVideo] += 5.0
	case strings.Contains(srcLower, "rutor:soft"):
		scores[CatSoftware] += 4.5
	case strings.Contains(srcLower, "rutor:games"):
		scores[CatGames] += 4.5
	}

	// Respect explicit item.Category hint as a soft prior (so strong content signals can still override mislabeled feeds)
	if hint := NormalizeCategory(item.Category); hint != "" && hint != CatAll && hint != "adult" {
		if _, ok := scores[hint]; ok {
			scores[hint] += 2.2
			if IsAdultCategory(hint) {
				isAdult = true
			}
		}
	}

	// 2. Content & format regex signals
	if reSigAdultGeneral.MatchString(blob) {
		isAdult = true
	}
	if reSigAdultGames.MatchString(blob) {
		scores[CatAdultGames] += 4.5
		isAdult = true
	}
	if reSigAdultJAV.MatchString(blob) {
		scores[CatAdultJAV] += 4.8
		isAdult = true
	}
	if reSigAdultAnime.MatchString(blob) {
		scores[CatAdultAnime] += 4.2
		isAdult = true
	}
	if reSigAdultManga.MatchString(blob) {
		scores[CatAdultManga] += 5.2
		isAdult = true
	}
	if reSigAdultCos.MatchString(blob) {
		scores[CatAdultCosplay] += 4.2
		isAdult = true
	}

	if reSigSoftStrong.MatchString(blob) {
		scores[CatSoftware] += 3.8
	} else if reSigSoftWeak.MatchString(blob) {
		scores[CatSoftware] += 1.4
	}

	if reSigGamesStrong.MatchString(blob) {
		scores[CatGames] += 4.2
	} else if reSigGamesWeak.MatchString(blob) {
		scores[CatGames] += 1.4
	}

	if reSigVideoStrong.MatchString(blob) {
		scores[CatVideo] += 4.2
	} else if reSigVideoWeak.MatchString(blob) {
		scores[CatVideo] += 1.2
	}

	if reExtBook.MatchString(item.Title) {
		scores[CatBooks] += 6.0
	} else if reSigBooksStrong.MatchString(blob) {
		scores[CatBooks] += 4.0
	} else if reSigBooksWeak.MatchString(blob) {
		scores[CatBooks] += 1.2
	}

	if reSigAudioStrong.MatchString(blob) {
		scores[CatAudio] += 4.0
	} else if reSigAudioWeak.MatchString(blob) {
		scores[CatAudio] += 1.2
	}

	// Link type hints
	for _, lk := range item.Links {
		switch strings.ToLower(lk.Type) {
		case "apk", "github":
			scores[CatSoftware] += 1.5
		}
	}

	// 3. Pick winning category (adult sub-categories compete first if isAdult is set)
	bestCat := ""
	bestScore := 0.0
	secondScore := 0.0

	checkPool := func(cats []string) {
		for _, c := range cats {
			sc := scores[c]
			if sc > bestScore {
				secondScore = bestScore
				bestScore = sc
				bestCat = c
			} else if sc > secondScore {
				secondScore = sc
			}
		}
	}

	if isAdult {
		checkPool([]string{CatAdultGames, CatAdultJAV, CatAdultAnime, CatAdultManga, CatAdultCosplay})
		if bestScore < 1.0 {
			// Adult item without strong sub-category signal: check if it's an adult APK/software
			if scores[CatSoftware] >= 3.0 {
				bestCat = CatAdultGames
				bestScore = scores[CatSoftware] * 0.7
			} else {
				bestCat = "adult"
			}
		}
	} else {
		checkPool([]string{CatSoftware, CatGames, CatVideo, CatBooks, CatAudio})
	}

	conf := 0.0
	if bestScore > 0 {
		margin := bestScore - secondScore
		conf = (bestScore / (bestScore + 3.0)) * (0.6 + 0.4*(margin/(bestScore+0.1)))
		if conf > 1.0 {
			conf = 1.0
		}
	}
	return ClassificationResult{
		Category:   bestCat,
		IsAdult:    isAdult,
		Confidence: conf,
	}
}

// MatchesRequestedCategory enforces strict cross-category isolation without dropping ambiguous valid items.
func MatchesRequestedCategory(requested string, classified ClassificationResult) bool {
	req := NormalizeCategory(requested)
	if req == "" || req == CatAll {
		return true
	}

	// Adult sub-category requested: item must be adult and not high-confidence another adult sub-category
	if IsAdultCategory(req) {
		if !classified.IsAdult {
			return false
		}
		if req == "adult" {
			return true
		}
		if classified.Category == req || classified.Category == "" || classified.Category == "adult" {
			return true
		}
		// Allow slight ambiguity only when confidence is very low (< 0.42)
		return classified.Confidence < 0.42
	}

	// Conventional category requested:
	if classified.Category == "" || classified.Category == req {
		return true
	}
	// Reject high-confidence mismatches (e.g. BluRay movie or PC Repack appearing inside Software)
	if classified.Confidence >= 0.52 {
		return false
	}
	return true
}

// ChannelMatchesCategory returns true if a preset channel belongs to the requested category.
func ChannelMatchesCategory(p PresetChannel, requested string) bool {
	req := NormalizeCategory(requested)
	if req == "" || req == CatAll {
		return true
	}
	if NormalizeCategory(p.Category) == req {
		return true
	}
	for _, c := range p.Categories {
		if NormalizeCategory(c) == req {
			return true
		}
	}
	// For video searches, general multi-pan channels are also eligible
	if req == CatVideo && strings.EqualFold(p.Category, "general") && !p.IsAdult {
		return true
	}
	// For adult sub-categories, generic "adult" channels act as fallback only when they have no specific sub-tags
	if IsAdultCategory(req) && p.IsAdult && NormalizeCategory(p.Category) == "adult" && len(p.Categories) == 0 {
		return true
	}
	return false
}
