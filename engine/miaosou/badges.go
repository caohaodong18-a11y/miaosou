package miaosou

import (
	"regexp"
	"strings"
)

var (
	reCodeFC2     = regexp.MustCompile(`(?i)\b(FC2-PPV-\d{5,8})\b`)
	reCodeDLsite  = regexp.MustCompile(`(?i)\b((?:RJ|VJ|BJ)\d{6,8})\b`)
	reCodeJAV     = regexp.MustCompile(`\b([A-Z]{2,6}-\d{3,5})\b`)
	reVersionTag  = regexp.MustCompile(`(?i)\b(v\d+(?:\.\d+){1,3})\b`)
	reSwitchFmt   = regexp.MustCompile(`(?i)\b(NSP|XCI|NSZ)\b`)
	rePlayStation = regexp.MustCompile(`(?i)\b(PS5|PS4|FPKG)\b`)
	reAndroidMod  = regexp.MustCompile(`(?i)\b(Mod\s*APK|XAPK|APK|ReVanced|Magisk|LSPosed)\b`)
	reCrackTag    = regexp.MustCompile(`(?i)\b(Pre-?Activated|Cracked|Crack|Keygen|Portable|Unlocked|Pro\s*Mod)\b`)
	reRepackTag   = regexp.MustCompile(`(?i)\b(FitGirl|DODI|ElAmigos|SteamRIP|RUNE|TENOKE|GOG|Repack)\b`)
	reAdultEngine = regexp.MustCompile(`(?i)\b(RPGM|RPG\s*Maker|Ren'?Py|Galgame|Eroge|SLG|F95|VN)\b`)
	reQualityTag2 = regexp.MustCompile(`(?i)\b(4K|2160p|1080p|REMUX|FLAC|Hi-?Res)\b`)
	reUncensored  = regexp.MustCompile(`(?i)(\buncensored\b|无修正|無修正|无码|步兵)`)
	reChineseLoc  = regexp.MustCompile(`(?i)(精翻汉化|官方中文|中文版|汉化版|中文字幕|\bchinese\s*(sub|ver|patch)\b)`)
)

// ExtractSmartBadges detects platform, crack/repack group, version, engine, DLsite RJ, and JAV/FC2 stickers.
func ExtractSmartBadges(title, snippet string) []string {
	blob := title + " " + truncateRunes(snippet, 160)
	var out []string
	seen := make(map[string]struct{})
	add := func(label string) {
		label = strings.TrimSpace(label)
		if label == "" || len(out) >= 6 {
			return
		}
		key := strings.ToLower(label)
		if _, ok := seen[key]; ok {
			return
		}
		seen[key] = struct{}{}
		out = append(out, label)
	}

	if m := reCodeFC2.FindStringSubmatch(blob); len(m) >= 2 {
		add(strings.ToUpper(m[1]))
	} else if m := reCodeDLsite.FindStringSubmatch(blob); len(m) >= 2 {
		add(strings.ToUpper(m[1]))
	} else if m := reCodeJAV.FindStringSubmatch(title); len(m) >= 2 {
		code := m[1]
		if !strings.HasPrefix(code, "UTF-") && !strings.HasPrefix(code, "ISO-") && !strings.HasPrefix(code, "X264") && !strings.HasPrefix(code, "X265") && !strings.HasPrefix(code, "WIN-") {
			add(code)
		}
	}
	if m := reAdultEngine.FindStringSubmatch(blob); len(m) >= 2 {
		add(m[1])
	}
	if m := reSwitchFmt.FindStringSubmatch(blob); len(m) >= 2 {
		add("Switch " + strings.ToUpper(m[1]))
	}
	if m := rePlayStation.FindStringSubmatch(blob); len(m) >= 2 {
		add(strings.ToUpper(m[1]))
	}
	if m := reAndroidMod.FindStringSubmatch(blob); len(m) >= 2 {
		add(m[1])
	}
	if m := reCrackTag.FindStringSubmatch(blob); len(m) >= 2 {
		add(m[1])
	}
	if m := reRepackTag.FindStringSubmatch(blob); len(m) >= 2 {
		add(m[1])
	}
	if m := reVersionTag.FindStringSubmatch(title); len(m) >= 2 {
		add(m[1])
	}
	if m := reQualityTag2.FindStringSubmatch(title); len(m) >= 2 {
		add(strings.ToUpper(m[1]))
	}
	if reUncensored.MatchString(blob) {
		add("无修正")
	}
	if reChineseLoc.MatchString(blob) {
		add("中文")
	}
	return out
}
