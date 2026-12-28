package io.miaosou.app.data

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

const val DEFAULT_SUBSCRIPTION_URL =
    "https://raw.githubusercontent.com/caohaodong18-a11y/miaosou/main/presets/channels.json"

@Serializable
enum class SearchMode(val apiValue: String, val label: String) {
    PAN("pan", "网盘资源"),
    POSTS("posts", "TG 纯帖"),
    DISCOVER("discover", "全网发现"),
}

@Serializable
enum class SortOrder(val apiValue: String, val label: String) {
    RELEVANCE("relevance", "综合相关"),
    NEWEST("newest", "最新发布"),
    SOURCES("sources", "来源最多"),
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
    val category: String = "general", // media | software | games | books | general | adult
    @SerialName("is_adult") val isAdult: Boolean = false,
    val enabled: Boolean = true,
    val tier: Int = 1,
    val description: String = "",
)

@Serializable
data class ChannelHealthInfo(
    val channel: String = "",
    @SerialName("ok_count") val okCount: Int = 0,
    @SerialName("fail_count") val failCount: Int = 0,
    @SerialName("hit_count") val hitCount: Int = 0,
    @SerialName("consecutive_fails") val consecutiveFails: Int = 0,
    @SerialName("last_error") val lastError: String = "",
    val healthy: Boolean = true,
)

@Serializable
data class SourceHealthResponse(
    val sources: List<ChannelHealthInfo> = emptyList(),
)

@Serializable
data class PresetsFileResponse(
    @SerialName("schema_version") val schemaVersion: Int = 1,
    val channels: List<ChannelSource> = emptyList(),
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
    val page: Int = 1,
    val cursors: Map<String, String> = emptyMap(),
    @SerialName("seen_ids") val seenIds: List<String> = emptyList(),
    @SerialName("seen_urls") val seenUrls: List<String> = emptyList(),
    @SerialName("strict_match") val strictMatch: Boolean = true,
    @SerialName("sort_by") val sortBy: String = "relevance",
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
    val page: Int = 1,
    @SerialName("total_raw") val totalRaw: Int = 0,
    @SerialName("total_folded") val totalFolded: Int = 0,
    @SerialName("skipped_seen") val skippedSeen: Int = 0,
    @SerialName("elapsed_ms") val elapsedMs: Long = 0,
    @SerialName("sources_hit") val sourcesHit: Int = 0,
    @SerialName("has_more") val hasMore: Boolean = false,
    @SerialName("next_cursors") val nextCursors: Map<String, String> = emptyMap(),
)

@Serializable
data class RuntimeConfigPayload(
    @SerialName("proxy_url") val proxyUrl: String = "",
    @SerialName("tg_mirror") val tgMirror: String = "",
)

@Serializable
data class MiaoSouState(
    val schemaVersion: Int = 2,
    val themeMode: ThemeMode = ThemeMode.AUTO,
    val accentPreset: AccentPalettePreset = AccentPalettePreset.ZINE_ACID,
    val useRemoteBackend: Boolean = false,
    val remoteBackendUrl: String = "",
    val proxyUrl: String = "",
    val tgMirror: String = "",
    val subscriptionUrl: String = DEFAULT_SUBSCRIPTION_URL,
    val strictMatch: Boolean = true,
    val pluginsEnabled: Boolean = true,
    val channels: List<ChannelSource> = defaultChannelSources(),
    val blockedChannels: List<String> = emptyList(),
    val blockedKeywords: List<String> = emptyList(),
    val bookmarks: List<BookmarkItem> = emptyList(),
    val bookmarkFolders: List<String> = listOf("默认收藏", "影视动漫", "软件工具", "游戏资源", "稍后看"),
    val searchHistory: List<String> = emptyList(),
)

/**
 * Portable full-config JSON bundle for 1-click tablet <-> phone synchronization.
 */
@Serializable
data class MiaoSouBackupBundle(
    val app: String = "MiaoSou",
    val schemaVersion: Int = 2,
    val exportedAtMs: Long = System.currentTimeMillis(),
    val channels: List<ChannelSource>,
    val blockedChannels: List<String>,
    val blockedKeywords: List<String>,
    val bookmarks: List<BookmarkItem>,
    val bookmarkFolders: List<String>,
    val tgMirror: String = "",
    val proxyUrl: String = "",
    val subscriptionUrl: String = DEFAULT_SUBSCRIPTION_URL,
)

fun defaultChannelSources(): List<ChannelSource> = listOf(
    // Fallback bootstrap set; engine /api/v2/presets automatically hydrates all 144 live-probed channels on first boot.
    ChannelSource("tgsearchers7", "资源宇宙7", "media", false, true, 1, "综合影视动漫网盘高产频道"),
    ChannelSource("Quark_Movies", "夸克云盘影视资源频道", "media", false, true, 1, "4K/高码率夸克网盘影视"),
    ChannelSource("Aliyun_4K_Movies", "阿里/夸克/百度4K影视", "media", false, true, 1, "蓝光/4K电影剧集"),
    ChannelSource("ucquark", "夸克百度UC迅雷资源分享", "media", false, true, 1, "多网盘同步影视"),
    ChannelSource("PanjClub", "盘酱酱Club", "media", false, true, 1, "多网盘影视纪录片"),
    ChannelSource("xx123pan", "123云盘资源频道", "media", false, true, 1, "不限速 123 云盘资源"),
    ChannelSource("shareAliyun", "阿里云盘发布频道", "media", false, true, 1, "老牌阿里云盘资源"),
    ChannelSource("bdwpzhpd", "百度网盘综合频道", "media", false, true, 1, "百度网盘综合资源"),
    ChannelSource("jnjy_5", "电影资源频道(4K/REMUX)", "media", false, true, 1, "4K/原盘电影"),
    ChannelSource("yunpanxunlei", "网盘资源收藏(迅雷)", "media", false, true, 1, "迅雷云盘资源"),
    ChannelSource("AppPie", "AppPie", "software", false, true, 1, "精选安卓/桌面效率工具"),
    ChannelSource("appmew", "APP喵 - 软件资源共享", "software", false, true, 1, "安卓 APK 与极客软件"),
    ChannelSource("abskoop", "ahhhhfs｜A姐分享", "software", false, true, 1, "奇趣软件与全网干货"),
    ChannelSource("apkdone", "APKDone Official", "software", false, true, 1, "Android APK 资源"),
    ChannelSource("NewlearnerChannel", "Newlearnerの自留地", "software", false, true, 1, "科技资讯与软件推荐"),
    ChannelSource("zaihuapd", "在花科技圈", "software", false, true, 1, "科技/软件/数字生活"),
    ChannelSource("LSPosed", "LSPosed", "software", false, true, 2, "安卓玩机框架"),
    ChannelSource("Revanced_Extended", "ReVanced Extended", "software", false, true, 2, "开源增强版应用"),
    ChannelSource("NsSwitchGame", "switch ns 游戏资源", "games", false, true, 1, "Switch NSP/XCI 游戏"),
    ChannelSource("PCGamesFreeDownload", "PC Games Free", "games", false, true, 2, "PC 单机与多平台游戏"),
    ChannelSource("fc2_share", "FC2每日推荐", "adult", true, true, 1, "成人向精选推荐"),
    ChannelSource("pikpak_share_cn", "PIKPAK资源分享", "adult", true, true, 1, "里区 PikPak 资源"),
)
