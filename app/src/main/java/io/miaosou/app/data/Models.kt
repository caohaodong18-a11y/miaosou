package io.miaosou.app.data

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

const val DEFAULT_SUBSCRIPTION_URL =
    "https://raw.githubusercontent.com/caohaodong18-a11y/miaosou/main/presets/channels.json"

@Serializable
enum class SearchMode(val apiValue: String, val label: String) {
    ALL("all", "全网联合"),
    TELEGRAM("telegram", "Telegram"),
    TORRENTS("torrents", "全网种子/开放站"),
}

@Serializable
enum class SearchCategory(val apiValue: String, val label: String, val isAdultOnly: Boolean = false) {
    ALL("all", "全部"),
    SOFTWARE("software", "软件·破解"),
    GAMES("games", "游戏"),
    VIDEO("video", "视频·动漫"),
    BOOKS("books", "电子书·漫"),
    AUDIO("audio", "音频·无损"),
    ADULT_ANIME("adult_anime", "里番·3D", true),
    ADULT_GAMES("adult_games", "黄油·Gal", true),
    ADULT_MANGA("adult_manga", "同人·漫画", true),
    ADULT_JAV("adult_jav", "JAV·FC2", true),
    ADULT_COSPLAY("adult_cosplay", "Cosplay·写真", true),
}

@Serializable
data class RpcPushPayload(
    @SerialName("client_type") val clientType: String = "aria2",
    val endpoint: String = "",
    val secret: String = "",
    val username: String = "",
    val password: String = "",
    val url: String = "",
    val title: String = "",
)

@Serializable
data class RpcPushResponse(
    val status: String = "",
    val message: String = "",
    val error: String = "",
)

@Serializable
enum class SortOrder(val apiValue: String, val label: String) {
    RELEVANCE("relevance", "综合相关"),
    SEEDERS("seeders", "做种最多"),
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
enum class SearchLanguage(val code: String, val label: String) {
    EN("en", "英"),
    JA("ja", "日"),
    RU("ru", "俄"),
}

@Serializable
enum class TranslatorMode(val apiValue: String, val label: String, val desc: String) {
    AUTO("auto", "AI 优先 · 免费兜底", "配置 API Key 后自动用 AI 精翻，否则用术语保护免费翻译"),
    LLM("llm", "仅 AI 语境精翻", "强制走 OpenAI 兼容接口，绝不机翻"),
    FREE("free", "零配置免费翻译", "无需 API Key，带资源圈术语保护词典"),
    OFF("off", "关闭翻译", "仅按原文检索与显示"),
}

@Serializable
data class TranslatorConfigPayload(
    val mode: String = "auto",
    @SerialName("base_url") val baseUrl: String = "",
    @SerialName("api_key") val apiKey: String = "",
    val model: String = "",
)

@Serializable
data class TranslateTestRequest(
    val kw: String = "老头环 破解版",
    val languages: List<String> = listOf("en", "ja", "ru"),
    val translator: TranslatorConfigPayload = TranslatorConfigPayload(),
    @SerialName("proxy_url") val proxyUrl: String = "",
)

@Serializable
data class TranslateTestResponse(
    @SerialName("effective_mode") val effectiveMode: String = "",
    @SerialName("llm_error") val llmError: String = "",
    @SerialName("translated_queries") val translatedQueries: Map<String, String> = emptyMap(),
    @SerialName("sample_card") val sampleCard: FoldedCard = FoldedCard(),
)

@Serializable
data class ChannelSource(
    val username: String,
    val title: String,
    val category: String = "general",
    val categories: List<String> = emptyList(),
    val lang: String = "zh",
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
data class SourceStatInfo(
    val name: String = "",
    val kind: String = "",
    val hits: Int = 0,
    @SerialName("elapsed_ms") val elapsedMs: Long = 0,
    val cached: Boolean = false,
    val error: String = "",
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
    @SerialName("title_zh") val titleZh: String = "",
    val snippet: String = "",
    @SerialName("snippet_zh") val snippetZh: String = "",
    @SerialName("translated_by") val translatedBy: String = "",
    val lang: String = "",
    val kind: String = "pan",
    @SerialName("is_adult") val isAdult: Boolean = false,
    @SerialName("primary_channel") val primaryChannel: String = "",
    @SerialName("source_site") val sourceSite: String = "",
    val category: String = "",
    val size: String = "",
    val seeders: Int = 0,
    val badges: List<String> = emptyList(),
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
    val category: String = "all",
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
    val languages: List<String> = emptyList(),
    @SerialName("translate_results") val translateResults: Boolean = true,
    val translator: TranslatorConfigPayload? = null,
    @SerialName("supports_patch") val supportsPatch: Boolean = true,
    @SerialName("bypass_cache") val bypassCache: Boolean = false,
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
data class CardTranslationPatch(
    val id: String = "",
    @SerialName("title_zh") val titleZh: String = "",
    @SerialName("snippet_zh") val snippetZh: String = "",
    @SerialName("translated_by") val translatedBy: String = "",
)

@Serializable
data class TranslatePatchEventData(
    val patches: List<CardTranslationPatch> = emptyList(),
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
    @SerialName("translated_queries") val translatedQueries: Map<String, String> = emptyMap(),
    @SerialName("source_stats") val sourceStats: List<SourceStatInfo> = emptyList(),
)

@Serializable
data class RuntimeConfigPayload(
    @SerialName("proxy_url") val proxyUrl: String = "",
    @SerialName("tg_mirror") val tgMirror: String = "",
)

@Serializable
data class MiaoSouState(
    val schemaVersion: Int = 6,
    val themeMode: ThemeMode = ThemeMode.AUTO,
    val accentPreset: AccentPalettePreset = AccentPalettePreset.ZINE_ACID,
    val useRemoteBackend: Boolean = false,
    val remoteBackendUrl: String = "",
    val proxyUrl: String = "",
    val tgMirror: String = "",
    val subscriptionUrl: String = DEFAULT_SUBSCRIPTION_URL,
    val strictMatch: Boolean = true,
    val pluginsEnabled: Boolean = true,
    val blurAdultImages: Boolean = true,
    val rpcClientType: String = "aria2",
    val rpcEndpoint: String = "",
    val rpcSecret: String = "",
    val rpcUsername: String = "",
    val rpcPassword: String = "",
    val searchLanguages: List<String> = emptyList(),
    val translateResults: Boolean = true,
    val translatorMode: TranslatorMode = TranslatorMode.AUTO,
    val translatorBaseUrl: String = "https://api.siliconflow.cn/v1",
    val translatorApiKey: String = "",
    val translatorModel: String = "Qwen/Qwen2.5-7B-Instruct",
    val channels: List<ChannelSource> = defaultChannelSources(),
    val blockedChannels: List<String> = emptyList(),
    val blockedKeywords: List<String> = emptyList(),
    val bookmarks: List<BookmarkItem> = emptyList(),
    val bookmarkFolders: List<String> = listOf("默认收藏", "软件破解", "游戏黄油", "影视动漫", "稍后看"),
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
    ChannelSource("tgsearchers7", "资源宇宙7", "video", listOf("video"), "zh", false, true, 1, "综合影视动漫网盘高产频道"),
    ChannelSource("Quark_Movies", "夸克云盘影视资源频道", "video", listOf("video"), "zh", false, true, 1, "4K/高码率夸克网盘影视"),
    ChannelSource("AppPie", "AppPie", "software", listOf("software"), "zh", false, true, 1, "精选安卓/桌面效率工具"),
    ChannelSource("appmew", "APP喵 - 软件资源共享", "software", listOf("software"), "zh", false, true, 1, "安卓 APK 与极客软件"),
    ChannelSource("abskoop", "ahhhhfs｜A姐分享", "software", listOf("software"), "zh", false, true, 1, "奇趣软件与全网干货"),
    ChannelSource("LDAPK", "零度资源分享-破解软件/游戏", "software", listOf("software", "games"), "zh", false, true, 1, "破解软件与游戏双栖大号"),
    ChannelSource("NsSwitchGame", "switch ns 游戏资源", "games", listOf("games"), "zh", false, true, 1, "Switch NSP/XCI 游戏"),
    ChannelSource("XHGame", "ACG绅士游戏/黄油精选", "adult_games", listOf("adult_games", "adult_anime"), "zh", true, true, 1, "二次元黄油精选"),
    ChannelSource("fc2_share", "FC2每日推荐", "adult_jav", listOf("adult_jav"), "ja", true, true, 1, "JAV/FC2 精选推荐"),
    ChannelSource("pikpak_share", "PIKPAK公益分享", "adult_jav", listOf("adult_jav", "adult_anime", "adult_games", "adult_cosplay"), "zh", true, true, 1, "里区综合资源"),
)
