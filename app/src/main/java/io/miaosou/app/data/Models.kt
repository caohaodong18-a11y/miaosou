package io.miaosou.app.data

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
enum class SearchMode(val apiValue: String, val label: String) {
    PAN("pan", "网盘资源"),
    POSTS("posts", "TG 纯帖"),
    DISCOVER("discover", "全网发现"),
}

/**
 * Tri-state adult content toggle:
 * - OFF   (default): conventional only
 * - MIXED (1 tap):   conventional + adult/niche
 * - ONLY  (2 taps):  adult/niche only
 */
@Serializable
enum class AdultMode(val apiValue: String, val label: String, val shortHint: String) {
    OFF("off", "常规", "默认关闭成人内容"),
    MIXED("mixed", "全量·含成人", "已开启成人内容混合搜索"),
    ONLY("only", "仅搜成人", "双击进入：仅搜索成人/小众频道"),
}

@Serializable
enum class ThemeMode(val label: String) {
    AUTO("跟随系统"),
    DARK("暗夜墨黑"),
    LIGHT("暖纸手账"),
}

@Serializable
enum class AccentPalettePreset(
    val label: String,
    val darkPrimaryArgb: Long,
    val darkSecondaryArgb: Long,
    val lightPrimaryArgb: Long,
    val lightSecondaryArgb: Long,
) {
    ZINE_ACID("酸柠电光", 0xFFE8FF3B, 0xFFFF2E88, 0xFFE8FF3B, 0xFFFF2E88),
    SAKURA_NEKO("樱花猫耳", 0xFFFF6BA9, 0xFFA78BFA, 0xFFE83E8C, 0xFF7C3AED),
    CYAN_CYBER("晴空电青", 0xFF00F0FF, 0xFF34D399, 0xFF0284C7, 0xFF059669),
    AMBER_WARM("琥珀暖橘", 0xFFFBBF24, 0xFFFB7185, 0xFFD97706, 0xFFE11D48),
}

@Serializable
data class ChannelSource(
    val username: String,
    val title: String,
    val category: String = "general", // media | software | books | general | adult
    val isAdult: Boolean = false,
    val enabled: Boolean = true,
    val description: String = "",
)

@Serializable
data class ResourceLink(
    val type: String = "direct",
    val url: String = "",
    val password: String = "",
    val source: String = "",
    val channel: String = "",
    @SerialName("post_url") val postUrl: String = "",
    val datetime: String = "",
)

@Serializable
data class FoldedCard(
    val id: String = "",
    @SerialName("group_key") val groupKey: String = "",
    val title: String = "",
    val snippet: String = "",
    val kind: String = "pan",
    @SerialName("is_adult") val isAdult: Boolean = false,
    @SerialName("primary_channel") val primaryChannel: String = "",
    val channels: List<String> = emptyList(),
    val sources: List<String> = emptyList(),
    @SerialName("source_count") val sourceCount: Int = 1,
    val links: List<ResourceLink> = emptyList(),
    @SerialName("cloud_types") val cloudTypes: List<String> = emptyList(),
    @SerialName("post_url") val postUrl: String = "",
    val images: List<String> = emptyList(),
    val tags: List<String> = emptyList(),
    val datetime: String = "",
    val score: Double = 0.0,
    @SerialName("discovered_channel") val discoveredChannel: String = "",
)

@Serializable
data class BookmarkItem(
    val id: String,
    val folder: String = "默认收藏",
    val savedAtMs: Long = System.currentTimeMillis(),
    val card: FoldedCard,
)

@Serializable
data class StreamRequestPayload(
    val kw: String,
    val mode: String,
    @SerialName("adult_mode") val adultMode: String,
    val channels: List<String> = emptyList(),
    @SerialName("adult_channels") val adultChannels: List<String> = emptyList(),
    @SerialName("plugins_enabled") val pluginsEnabled: Boolean = true,
    @SerialName("blocked_channels") val blockedChannels: List<String> = emptyList(),
    @SerialName("blocked_keywords") val blockedKeywords: List<String> = emptyList(),
    @SerialName("tg_mirror") val tgMirror: String = "",
    @SerialName("proxy_url") val proxyUrl: String = "",
)

@Serializable
data class ProgressEventData(
    val done: Int = 0,
    val total: Int = 1,
    val stage: String = "",
    @SerialName("elapsed_ms") val elapsedMs: Long = 0,
)

@Serializable
data class BatchEventData(
    val stage: String = "",
    val cards: List<FoldedCard> = emptyList(),
)

@Serializable
data class DoneEventData(
    @SerialName("total_raw") val totalRaw: Int = 0,
    @SerialName("total_folded") val totalFolded: Int = 0,
    @SerialName("elapsed_ms") val elapsedMs: Long = 0,
    @SerialName("sources_hit") val sourcesHit: Int = 0,
)

@Serializable
data class RuntimeConfigPayload(
    @SerialName("proxy_url") val proxyUrl: String = "",
    @SerialName("tg_mirror") val tgMirror: String = "",
)

@Serializable
data class MiaoSouState(
    val schemaVersion: Int = 1,
    val themeMode: ThemeMode = ThemeMode.AUTO,
    val accentPreset: AccentPalettePreset = AccentPalettePreset.ZINE_ACID,
    val useRemoteBackend: Boolean = false,
    val remoteBackendUrl: String = "",
    val proxyUrl: String = "",
    val tgMirror: String = "",
    val pluginsEnabled: Boolean = true,
    val channels: List<ChannelSource> = defaultChannelSources(),
    val blockedChannels: List<String> = emptyList(),
    val blockedKeywords: List<String> = emptyList(),
    val bookmarks: List<BookmarkItem> = emptyList(),
    val bookmarkFolders: List<String> = listOf("默认收藏", "影视动漫", "软件工具", "稍后看"),
    val searchHistory: List<String> = emptyList(),
)

/**
 * Portable full-config JSON bundle for 1-click tablet <-> phone synchronization.
 */
@Serializable
data class MiaoSouBackupBundle(
    val app: String = "MiaoSou",
    val schemaVersion: Int = 1,
    val exportedAtMs: Long = System.currentTimeMillis(),
    val channels: List<ChannelSource>,
    val blockedChannels: List<String>,
    val blockedKeywords: List<String>,
    val bookmarks: List<BookmarkItem>,
    val bookmarkFolders: List<String>,
    val tgMirror: String = "",
    val proxyUrl: String = "",
)

fun defaultChannelSources(): List<ChannelSource> = listOf(
    // Media
    ChannelSource("tgsearchers7", "TG 综合资源站", "media", false, true, "综合影视动漫网盘高产频道"),
    ChannelSource("Quark_Movies", "夸克影视精选", "media", false, true, "4K/高码率夸克网盘影视"),
    ChannelSource("Aliyun_4K_Movies", "阿里4K影视", "media", false, true, "阿里云盘蓝光/4K电影剧集"),
    ChannelSource("ucquark", "UC/夸克资源库", "media", false, true, "多网盘同步影视与剧集"),
    ChannelSource("yunpanpan", "云盘盘综合", "media", false, true, "热门网盘资源聚合"),
    ChannelSource("PanjClub", "盘友俱乐部", "media", false, true, "多网盘影视纪录片分享"),
    ChannelSource("tianyirigeng", "天翼日更", "media", false, true, "天翼云盘每日更新"),
    ChannelSource("xx123pan", "123云盘资源", "media", false, true, "不限速 123 云盘影视软件"),
    ChannelSource("shareAliyun", "阿里云盘分享", "media", false, true, "老牌阿里云盘资源频道"),
    ChannelSource("bdwpzhpd", "百度网盘综合", "media", false, true, "百度网盘大合集"),
    ChannelSource("oneonefive", "115网盘精选", "media", false, true, "115 高码影视与合集"),
    ChannelSource("guaguale115", "刮刮乐115", "media", false, true, "115/磁力精品影视"),
    ChannelSource("AnimeShareCN", "动漫资源分享", "media", false, true, "新番/剧场版/无损OST"),
    ChannelSource("FLAC_Music_Share", "无损音乐库", "media", false, true, "FLAC/Hi-Res 专辑分享"),
    // Software & APK
    ChannelSource("AppPie", "AppPie 软件派", "software", false, true, "精选安卓/桌面效率工具"),
    ChannelSource("awesome_apk", "Awesome APK", "software", false, true, "开源与精选 Android APK"),
    ChannelSource("Android_App_Share", "安卓软件分享", "software", false, true, "实用安卓工具与更新"),
    ChannelSource("NewlearnerChannel", "Newlearnerの自留地", "software", false, true, "科技资讯与软件推荐"),
    ChannelSource("zaihuapd", "在花频道", "software", false, true, "科技/软件/数字生活"),
    ChannelSource("geek_tools_share", "极客工具箱", "software", false, true, "开发者与效率神器"),
    ChannelSource("windows_soft_cn", "PC 软件精选", "software", false, true, "Windows/Mac 便携工具"),
    // Books & General
    ChannelSource("book_share_cn", "电子书库", "books", false, true, "EPUB/PDF/Kindle 书籍"),
    ChannelSource("pdf_study_hub", "学习资料库", "books", false, true, "技术书籍、教程与公开课"),
    ChannelSource("lightnovel_share", "轻小说与漫画", "books", false, true, "轻小说/日漫网盘合集"),
    ChannelSource("zyfb123", "资源发布综合", "general", false, true, "全品类网盘与文档资料"),
    // Adult / Niche (strictly isolated)
    ChannelSource("jav_magnet_hub", "日系磁力索引", "adult", true, true, "成人向磁力与番号索引"),
    ChannelSource("acg_r18_archive", "ACG 里区归档", "adult", true, true, "本子/同人/成人向ACG"),
    ChannelSource("cos_photo_r18", "写真与图集归档", "adult", true, true, "私房/Cosplay 套图资源"),
    ChannelSource("galgame_r18_cn", "Galgame/视觉小说", "adult", true, true, "汉化拔作/视觉小说资源"),
    ChannelSource("nsfw_pan_share", "里区网盘分享", "adult", true, true, "小众成人向网盘合集"),
)
