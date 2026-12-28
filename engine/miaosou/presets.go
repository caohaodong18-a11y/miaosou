package miaosou

// DefaultPresetChannels returns the curated built-in public channel catalog.
// Conventional channels cover media, software/APK, books/learning, and general pan resources.
// Adult/niche channels are strictly tagged with IsAdult=true and never queried when AdultMode=="off".
func DefaultPresetChannels() []PresetChannel {
	return []PresetChannel{
		// --- Media: Film, Anime, Music, Drama ---
		{Username: "tgsearchers7", Title: "TG 综合资源站", Category: "media", Description: "综合影视动漫网盘高产频道"},
		{Username: "Quark_Movies", Title: "夸克影视精选", Category: "media", Description: "4K/高码率夸克网盘影视"},
		{Username: "Aliyun_4K_Movies", Title: "阿里4K影视", Category: "media", Description: "阿里云盘蓝光/4K电影剧集"},
		{Username: "ucquark", Title: "UC/夸克资源库", Category: "media", Description: "多网盘同步影视与剧集"},
		{Username: "yunpanpan", Title: "云盘盘综合", Category: "media", Description: "热门网盘资源聚合"},
		{Username: "PanjClub", Title: "盘友俱乐部", Category: "media", Description: "多网盘影视纪录片分享"},
		{Username: "tianyirigeng", Title: "天翼日更", Category: "media", Description: "天翼云盘每日更新"},
		{Username: "xx123pan", Title: "123云盘资源", Category: "media", Description: "不限速 123 云盘影视软件"},
		{Username: "shareAliyun", Title: "阿里云盘分享", Category: "media", Description: "老牌阿里云盘资源频道"},
		{Username: "bdwpzhpd", Title: "百度网盘综合", Category: "media", Description: "百度网盘大合集"},
		{Username: "oneonefive", Title: "115网盘精选", Category: "media", Description: "115 高码影视与合集"},
		{Username: "guaguale115", Title: "刮刮乐115", Category: "media", Description: "115/磁力精品影视"},
		{Username: "AnimeShareCN", Title: "动漫资源分享", Category: "media", Description: "新番/剧场版/无损OST"},
		{Username: "FLAC_Music_Share", Title: "无损音乐库", Category: "media", Description: "FLAC/Hi-Res 专辑分享"},

		// --- Software / APK / Tools / Tech ---
		{Username: "AppPie", Title: "AppPie 软件派", Category: "software", Description: "精选安卓/桌面效率工具"},
		{Username: "awesome_apk", Title: "Awesome APK", Category: "software", Description: "开源与精选 Android APK"},
		{Username: "Android_App_Share", Title: "安卓软件分享", Category: "software", Description: "实用安卓工具与更新"},
		{Username: "NewlearnerChannel", Title: "Newlearnerの自留地", Category: "software", Description: "科技资讯与软件推荐"},
		{Username: "zaihuapd", Title: "在花频道", Category: "software", Description: "科技/软件/数字生活"},
		{Username: "geek_tools_share", Title: "极客工具箱", Category: "software", Description: "开发者与效率神器"},
		{Username: "windows_soft_cn", Title: "PC 软件精选", Category: "software", Description: "Windows/Mac 便携工具"},

		// --- Books / Comics / Learning ---
		{Username: "book_share_cn", Title: "电子书库", Category: "books", Description: "EPUB/PDF/Kindle 书籍"},
		{Username: "pdf_study_hub", Title: "学习资料库", Category: "books", Description: "技术书籍、教程与公开课"},
		{Username: "lightnovel_share", Title: "轻小说与漫画", Category: "books", Description: "轻小说/日漫网盘合集"},
		{Username: "zyfb123", Title: "资源发布综合", Category: "general", Description: "全品类网盘与文档资料"},

		// --- Adult / Niche (Strictly isolated; disabled by default) ---
		{Username: "jav_magnet_hub", Title: "日系磁力索引", Category: "adult", IsAdult: true, Description: "成人向磁力与番号索引"},
		{Username: "acg_r18_archive", Title: "ACG 里区归档", Category: "adult", IsAdult: true, Description: "本子/同人/成人向ACG"},
		{Username: "cos_photo_r18", Title: "写真与图集归档", Category: "adult", IsAdult: true, Description: "私房/Cosplay 套图资源"},
		{Username: "galgame_r18_cn", Title: "Galgame/视觉小说", Category: "adult", IsAdult: true, Description: "汉化拔作/视觉小说资源"},
		{Username: "nsfw_pan_share", Title: "里区网盘分享", Category: "adult", IsAdult: true, Description: "小众成人向网盘合集"},
	}
}

// DefaultConventionalChannelNames returns usernames of all non-adult preset channels.
func DefaultConventionalChannelNames() []string {
	presets := DefaultPresetChannels()
	out := make([]string, 0, len(presets))
	for _, p := range presets {
		if !p.IsAdult {
			out = append(out, p.Username)
		}
	}
	return out
}

// DefaultAdultChannelNames returns usernames of all adult/niche preset channels.
func DefaultAdultChannelNames() []string {
	presets := DefaultPresetChannels()
	out := make([]string, 0, 8)
	for _, p := range presets {
		if p.IsAdult {
			out = append(out, p.Username)
		}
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
