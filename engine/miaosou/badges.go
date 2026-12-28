package miaosou

import (
	"regexp"
	"strings"
)

var (
	reCodeFC2     = regexp.MustCompile(`(?i)\b(FC2-PPV-\d{5,8})\b`)
	reCodeJAV     = regexp.MustCompile(`\b([A-Z]{2,6}-\d{3,5})\b`)
	reVersionTag  = regexp.MustCompile(`(?i)\b(v\d+(?:\.\d+){1,3})\b`)
	reSwitchFmt   = regexp.MustCompile(`(?i)\b(NSP|XCI|NSZ)\b`)
	rePlayStation = regexp.MustCompile(`(?i)\b(PS5|PS4|FPKG)\b`)
	reAndroidMod  = regexp.MustCompile(`(?i)\b(Mod\s*APK|APK|ReVanced|Magisk|LSPosed)\b`)
	reRepackTag   = regexp.MustCompile(`(?i)\b(FitGirl|DODI|ElAmigos|SteamRIP|RUNE|TENOKE|GOG|Portable|Repack)\b`)
	reQualityTag2 = regexp.MustCompile(`(?i)\b(4K|2160p|1080p|REMUX|FLAC|Hi-?Res)\b`)
	reUncensored  = regexp.MustCompile(`(?i)(\buncensored\b|无修正|無修正|步兵)`)
)

// ExtractSmartBadges detects platform, version, repack group, quality, and JAV/FC2 code stickers.
func ExtractSmartBadges(title, snippet string) []string {
	blob := title + " " + truncateRunes(snippet, 120)
	var out []string
	seen := make(map[string]struct{})
	add := func(label string) {
		label = strings.TrimSpace(label)
		if label == "" || len(out) >= 5 {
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
	} else if m := reCodeJAV.FindStringSubmatch(title); len(m) >= 2 {
		code := m[1]
		if !strings.HasPrefix(code, "UTF-") && !strings.HasPrefix(code, "ISO-") && !strings.HasPrefix(code, "X264") && !strings.HasPrefix(code, "X265") {
			add(code)
		}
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
	return out
}
