package io.miaosou.app.ui

import android.app.Application
import androidx.lifecycle.AndroidViewModel
import androidx.lifecycle.viewModelScope
import io.miaosou.app.MiaoSouApplication
import io.miaosou.app.data.AdultMode
import io.miaosou.app.data.ChannelHealthInfo
import io.miaosou.app.data.DoneEventData
import io.miaosou.app.data.FoldedCard
import io.miaosou.app.data.ProgressEventData
import io.miaosou.app.data.RpcPushPayload
import io.miaosou.app.data.SearchCategory
import io.miaosou.app.data.SearchMode
import io.miaosou.app.data.SortOrder
import io.miaosou.app.data.StreamEvent
import io.miaosou.app.data.StreamRequestPayload
import io.miaosou.app.data.TranslateTestRequest
import io.miaosou.app.data.TranslatorConfigPayload
import io.miaosou.app.data.TranslatorMode
import io.miaosou.app.engine.EngineProcessManager
import io.miaosou.app.engine.EngineStatus
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

private data class DigSession(
    val page: Int = 0,
    val cursors: Map<String, String> = emptyMap(),
    val seenIds: LinkedHashSet<String> = LinkedHashSet(),
    val seenUrls: LinkedHashSet<String> = LinkedHashSet(),
    val cardMap: LinkedHashMap<String, FoldedCard> = LinkedHashMap(),
    val hasMore: Boolean = true,
    val totalSkipped: Int = 0,
)

data class SearchUiState(
    val query: String = "",
    val mode: SearchMode = SearchMode.TELEGRAM,
    val category: SearchCategory = SearchCategory.ALL,
    val adultMode: AdultMode = AdultMode.OFF,
    val sortOrder: SortOrder = SortOrder.RELEVANCE,
    val selectedCloudFilter: String = "all",
    val selectedLangFilter: String = "all",
    val isSearching: Boolean = false,
    val isDiggingMore: Boolean = false,
    val currentPage: Int = 0,
    val hasMore: Boolean = false,
    val totalSkippedSeen: Int = 0,
    val progress: ProgressEventData? = null,
    val doneInfo: DoneEventData? = null,
    val translatedQueries: Map<String, String> = emptyMap(),
    val cards: List<FoldedCard> = emptyList(),
    val errorMessage: String? = null,
)

class MiaoSouViewModel(application: Application) : AndroidViewModel(application) {
    private val app = application as MiaoSouApplication
    val store = app.store
    val engineManager = app.engineManager
    private val apiClient = app.apiClient

    val appState = store.state
    val engineStatus: StateFlow<EngineStatus> = engineManager.status
    val engineError: StateFlow<String?> = engineManager.lastError

    private val _searchUi = MutableStateFlow(SearchUiState())
    val searchUi: StateFlow<SearchUiState> = _searchUi.asStateFlow()

    private val _sourceHealth = MutableStateFlow<Map<String, ChannelHealthInfo>>(emptyMap())
    val sourceHealth: StateFlow<Map<String, ChannelHealthInfo>> = _sourceHealth.asStateFlow()

    private val _toastMessage = MutableStateFlow<String?>(null)
    val toastMessage: StateFlow<String?> = _toastMessage.asStateFlow()

    // Per-session cursor & seen memory keyed by (keyword, mode, adultMode)
    private val sessions = HashMap<String, DigSession>()
    private var searchJob: Job? = null

    init {
        bootEngineIfNeeded()
    }

    private fun sessionKey(kw: String, mode: SearchMode, cat: SearchCategory, adult: AdultMode, langs: List<String>): String =
        "${kw.trim().lowercase()}|${mode.apiValue}|${cat.apiValue}|${adult.apiValue}|${langs.sorted().joinToString(",")}"

    fun bootEngineIfNeeded() {
        val s = store.state.value
        if (s.useRemoteBackend && s.remoteBackendUrl.isNotBlank()) {
            engineManager.setRemoteMode()
            hydratePresetsIfNeeded()
        } else {
            viewModelScope.launch {
                engineManager.ensureStarted(proxyUrl = s.proxyUrl, tgMirror = s.tgMirror)
                if (engineManager.status.value == EngineStatus.READY) {
                    hydratePresetsIfNeeded()
                }
            }
        }
    }

    private fun hydratePresetsIfNeeded() {
        val curState = store.state.value
        val needsV5Refresh = curState.schemaVersion < 5 || curState.channels.size < 300
        if (!needsV5Refresh) return
        viewModelScope.launch {
            apiClient.fetchEnginePresets(activeBaseUrl()).onSuccess { presets ->
                if (curState.schemaVersion < 5 && presets.isNotEmpty()) {
                    val presetKeys = presets.map { it.username.lowercase() }.toSet()
                    val customKept = curState.channels.filter { !presetKeys.contains(it.username.lowercase()) && it.category != "media" }
                    val merged = presets + customKept
                    store.mutate { s -> s.copy(schemaVersion = 5, channels = merged) }
                    showToast("已升级至 v1.5 超广度活源库（共 ${merged.size} 个实测活源）")
                } else {
                    val added = store.mergeSubscribedChannels(presets)
                    if (added > 0) {
                        showToast("已自动加载 $added 个实测活跃公开频道")
                    }
                }
            }
        }
    }

    fun consumeToast() {
        _toastMessage.value = null
    }

    fun showToast(msg: String) {
        _toastMessage.value = msg
    }

    fun activeBaseUrl(): String {
        val s = store.state.value
        return if (s.useRemoteBackend && s.remoteBackendUrl.isNotBlank()) {
            s.remoteBackendUrl.trimEnd('/')
        } else {
            EngineProcessManager.LOCAL_BASE_URL
        }
    }

    fun setQuery(q: String) {
        _searchUi.update { it.copy(query = q) }
    }

    fun setMode(mode: SearchMode) {
        _searchUi.update { it.copy(mode = mode, selectedCloudFilter = "all", selectedLangFilter = "all") }
        if (_searchUi.value.query.isNotBlank()) {
            executeSearch(forceReset = false)
        }
    }

    fun setCategory(category: SearchCategory) {
        val nextAdult = if (category.isAdultOnly && _searchUi.value.adultMode == AdultMode.OFF) {
            AdultMode.ONLY
        } else {
            _searchUi.value.adultMode
        }
        _searchUi.update { it.copy(category = category, adultMode = nextAdult) }
        if (_searchUi.value.query.isNotBlank()) {
            executeSearch(forceReset = false)
        }
    }

    fun setAdultMode(mode: AdultMode) {
        val curCat = _searchUi.value.category
        val nextCat = if (mode == AdultMode.OFF && curCat.isAdultOnly) SearchCategory.ALL else curCat
        _searchUi.update { it.copy(adultMode = mode, category = nextCat) }
        showToast(mode.shortHint)
        if (_searchUi.value.query.isNotBlank()) {
            executeSearch(forceReset = false)
        }
    }

    fun saveRpcConfig(clientType: String, endpoint: String, secret: String, username: String, password: String) {
        store.mutate {
            it.copy(
                rpcClientType = clientType,
                rpcEndpoint = endpoint.trim(),
                rpcSecret = secret.trim(),
                rpcUsername = username.trim(),
                rpcPassword = password,
            )
        }
        showToast("离线下载器 RPC 配置已保存")
    }

    fun pushLinkToRpc(url: String, title: String = "") {
        val s = store.state.value
        if (s.rpcEndpoint.isBlank()) {
            showToast("请先在「设置 → 远程离线下载器」填写 Aria2 或 qBittorrent 地址")
            return
        }
        viewModelScope.launch {
            showToast("正在推送至 ${if (s.rpcClientType == "qbittorrent") "qBittorrent" else "Aria2"}…")
            apiClient.pushToRpc(
                activeBaseUrl(),
                RpcPushPayload(
                    clientType = s.rpcClientType,
                    endpoint = s.rpcEndpoint,
                    secret = s.rpcSecret,
                    username = s.rpcUsername,
                    password = s.rpcPassword,
                    url = url,
                    title = title,
                ),
            ).onSuccess { msg -> showToast(msg) }
                .onFailure { err -> showToast("离线推送失败：${err.message}") }
        }
    }

    fun setSortOrder(order: SortOrder) {
        _searchUi.update { ui ->
            ui.copy(sortOrder = order, cards = applySort(ui.cards, order))
        }
    }

    fun setCloudFilter(filter: String) {
        _searchUi.update { it.copy(selectedCloudFilter = filter) }
    }

    fun setLangFilter(lang: String) {
        _searchUi.update { it.copy(selectedLangFilter = lang) }
    }

    fun toggleSearchLanguage(code: String) {
        val c = code.lowercase()
        store.mutate { s ->
            val next = if (s.searchLanguages.contains(c)) {
                s.searchLanguages - c
            } else {
                s.searchLanguages + c
            }
            s.copy(searchLanguages = next)
        }
        val active = store.state.value.searchLanguages
        showToast(
            if (active.isEmpty()) "已切回仅中文原词检索"
            else "已联动多语种检索：${active.joinToString(" / ") { it.uppercase() }}（含全网发现）",
        )
    }

    fun saveTranslatorConfig(
        mode: TranslatorMode,
        baseUrl: String,
        apiKey: String,
        model: String,
        translateResults: Boolean,
    ) {
        store.mutate {
            it.copy(
                translatorMode = mode,
                translatorBaseUrl = baseUrl.trim(),
                translatorApiKey = apiKey.trim(),
                translatorModel = model.trim(),
                translateResults = translateResults,
            )
        }
        showToast("翻译引擎配置已保存")
    }

    fun testTranslator(
        mode: TranslatorMode,
        baseUrl: String,
        apiKey: String,
        model: String,
        onResult: (String) -> Unit,
    ) {
        viewModelScope.launch {
            val s = store.state.value
            val req = TranslateTestRequest(
                kw = "老头环 破解版",
                languages = listOf("en", "ja", "ru"),
                translator = TranslatorConfigPayload(
                    mode = mode.apiValue,
                    baseUrl = baseUrl.trim(),
                    apiKey = apiKey.trim(),
                    model = model.trim(),
                ),
                proxyUrl = s.proxyUrl,
            )
            apiClient.testTranslation(activeBaseUrl(), req)
                .onSuccess { res ->
                    val qSummary = res.translatedQueries.entries.joinToString(" · ") { "${it.key.uppercase()}: ${it.value}" }
                    val cardTitle = res.sampleCard.titleZh.ifBlank { res.sampleCard.title }
                    val byLabel = if (res.sampleCard.translatedBy == "ai") "AI 语境精翻" else "术语保护免费兜底"
                    val errLine = if (res.llmError.isNotBlank()) "\n⚠ AI 接口返回：${res.llmError}" else ""
                    onResult("模式：$byLabel$errLine\n扩词：${qSummary.ifBlank { "(无)" }}\n样卡译文：$cardTitle")
                }
                .onFailure { err ->
                    onResult("测试失败：${err.message}")
                }
        }
    }

    /**
     * Executes a search. If the same (keyword, mode, adultMode) was already searched in this session
     * and [forceReset] is false, it automatically digs the next historical page excluding already-seen cards.
     */
    fun executeSearch(overrideQuery: String? = null, forceReset: Boolean = false) {
        val kw = (overrideQuery ?: _searchUi.value.query).trim()
        if (kw.isEmpty()) return
        if (overrideQuery != null) {
            _searchUi.update { it.copy(query = kw) }
        }

        val currentUi = _searchUi.value
        val langs = store.state.value.searchLanguages
        val key = sessionKey(kw, currentUi.mode, currentUi.category, currentUi.adultMode, langs)
        if (forceReset) {
            sessions.remove(key)
        }

        val existing = sessions[key]
        if (existing != null && existing.page >= 1 && !forceReset) {
            // Re-searching same keyword -> skip seen and dig deeper!
            runSearchPage(kw = kw, appendToExisting = true)
        } else {
            runSearchPage(kw = kw, appendToExisting = false)
        }
    }

    fun digMore() {
        val kw = _searchUi.value.query.trim()
        if (kw.isEmpty() || _searchUi.value.isSearching) return
        runSearchPage(kw = kw, appendToExisting = true)
    }

    fun resetCurrentKeyword() {
        val ui = _searchUi.value
        if (ui.query.isBlank()) return
        sessions.remove(sessionKey(ui.query, ui.mode, ui.category, ui.adultMode, store.state.value.searchLanguages))
        showToast("已重置游标，回到最新第 1 页")
        runSearchPage(kw = ui.query.trim(), appendToExisting = false)
    }

    private fun runSearchPage(kw: String, appendToExisting: Boolean) {
        val currentUi = _searchUi.value
        if (currentUi.adultMode != AdultMode.ONLY) {
            store.addSearchHistory(kw)
        }

        val langs = store.state.value.searchLanguages
        val key = sessionKey(kw, currentUi.mode, currentUi.category, currentUi.adultMode, langs)
        val session = if (appendToExisting) {
            sessions.getOrPut(key) { DigSession() }
        } else {
            DigSession().also { sessions[key] = it }
        }
        val nextPage = session.page + 1

        searchJob?.cancel()
        searchJob = viewModelScope.launch {
            val s = store.state.value
            if (!s.useRemoteBackend && engineManager.status.value != EngineStatus.READY) {
                engineManager.ensureStarted(proxyUrl = s.proxyUrl, tgMirror = s.tgMirror)
            }

            _searchUi.update {
                it.copy(
                    isSearching = true,
                    isDiggingMore = appendToExisting,
                    errorMessage = null,
                    progress = ProgressEventData(done = 0, total = 1, stage = "第 $nextPage 轮连接引擎…"),
                    cards = if (appendToExisting) it.cards else emptyList(),
                )
            }

            val regularChannels = s.channels.filter { !it.isAdult && it.enabled }
                .sortedBy { it.tier }
                .map { it.username }
            val adultChannels = s.channels.filter { it.isAdult && it.enabled }
                .sortedBy { it.tier }
                .map { it.username }

            val payload = StreamRequestPayload(
                kw = kw,
                mode = currentUi.mode.apiValue,
                category = currentUi.category.apiValue,
                adultMode = currentUi.adultMode.apiValue,
                page = nextPage,
                cursors = session.cursors,
                seenIds = session.seenIds.toList(),
                seenUrls = session.seenUrls.take(400),
                strictMatch = s.strictMatch,
                sortBy = currentUi.sortOrder.apiValue,
                channels = regularChannels,
                adultChannels = adultChannels,
                pluginsEnabled = s.pluginsEnabled,
                blockedChannels = s.blockedChannels,
                blockedKeywords = s.blockedKeywords,
                tgMirror = s.tgMirror,
                proxyUrl = s.proxyUrl,
                languages = s.searchLanguages,
                translateResults = s.translateResults,
                translator = TranslatorConfigPayload(
                    mode = s.translatorMode.apiValue,
                    baseUrl = s.translatorBaseUrl,
                    apiKey = s.translatorApiKey,
                    model = s.translatorModel,
                ),
            )

            var newCardsThisRound = 0

            apiClient.streamSearch(activeBaseUrl(), payload).collect { ev ->
                when (ev) {
                    is StreamEvent.Progress -> {
                        _searchUi.update { it.copy(progress = ev.data) }
                    }
                    is StreamEvent.Batch -> {
                        for (card in ev.data.cards) {
                            if (!session.cardMap.containsKey(card.id)) {
                                newCardsThisRound++
                            }
                            session.cardMap[card.id] = card
                            session.seenIds.add(card.id)
                            for (lk in card.links) {
                                if (lk.url.isNotBlank()) {
                                    session.seenUrls.add(lk.url.trim().trimEnd('/').lowercase())
                                }
                            }
                        }
                        val sorted = applySort(session.cardMap.values.toList(), _searchUi.value.sortOrder)
                        _searchUi.update { it.copy(cards = sorted) }
                    }
                    is StreamEvent.Done -> {
                        val updatedSession = session.copy(
                            page = ev.data.page.coerceAtLeast(nextPage),
                            cursors = ev.data.nextCursors.ifEmpty { session.cursors },
                            hasMore = ev.data.hasMore,
                            totalSkipped = session.totalSkipped + ev.data.skippedSeen,
                        )
                        sessions[key] = updatedSession
                        _searchUi.update {
                            it.copy(
                                isSearching = false,
                                isDiggingMore = false,
                                currentPage = updatedSession.page,
                                hasMore = updatedSession.hasMore,
                                totalSkippedSeen = updatedSession.totalSkipped,
                                translatedQueries = ev.data.translatedQueries.ifEmpty { it.translatedQueries },
                                doneInfo = ev.data,
                            )
                        }
                        if (appendToExisting) {
                            showToast(
                                if (newCardsThisRound > 0) "第 ${updatedSession.page} 轮新挖出 $newCardsThisRound 张不重复资源卡"
                                else "本轮已跳过 ${ev.data.skippedSeen} 条重复，可继续深挖下一梯队源",
                            )
                        }
                        refreshSourceHealth()
                    }
                    is StreamEvent.Error -> {
                        _searchUi.update {
                            it.copy(isSearching = false, isDiggingMore = false, errorMessage = ev.message)
                        }
                    }
                }
            }
            _searchUi.update { it.copy(isSearching = false, isDiggingMore = false) }
        }
    }

    private fun applySort(cards: List<FoldedCard>, order: SortOrder): List<FoldedCard> = when (order) {
        SortOrder.RELEVANCE -> cards.sortedWith(compareByDescending<FoldedCard> { it.score }.thenByDescending { it.datetime })
        SortOrder.SEEDERS -> cards.sortedWith(compareByDescending<FoldedCard> { it.seeders }.thenByDescending { it.score })
        SortOrder.NEWEST -> cards.sortedWith(compareByDescending<FoldedCard> { it.datetime }.thenByDescending { it.score })
        SortOrder.SOURCES -> cards.sortedWith(compareByDescending<FoldedCard> { it.sourceCount }.thenByDescending { it.links.size }.thenByDescending { it.score })
    }

    fun cancelSearch() {
        searchJob?.cancel()
        _searchUi.update { it.copy(isSearching = false, isDiggingMore = false) }
    }

    fun blockChannelAndPurge(channel: String) {
        if (channel.isBlank()) return
        store.blockChannel(channel)
        _searchUi.update { ui ->
            ui.copy(cards = ui.cards.filterNot { it.primaryChannel.equals(channel, ignoreCase = true) })
        }
        showToast("已拉黑频道 @$channel")
    }

    fun subscribeDiscoveredChannel(channel: String, isAdult: Boolean) {
        val added = store.addChannelSource(username = channel, isAdult = isAdult)
        showToast(if (added) "已收录 @$channel 到你的频道源" else "@$channel 已在频道源中")
    }

    fun refreshRemoteSubscription(url: String? = null) {
        val target = (url ?: store.state.value.subscriptionUrl).trim()
        if (target.isEmpty()) {
            showToast("请先填写远程订阅 JSON 地址")
            return
        }
        store.mutate { it.copy(subscriptionUrl = target) }
        viewModelScope.launch {
            showToast("正在拉取最新活跃频道订阅源…")
            apiClient.fetchRemoteSubscription(target)
                .onSuccess { list ->
                    val added = store.mergeSubscribedChannels(list)
                    showToast("订阅刷新成功：共 ${list.size} 源，新增 $added 个频道")
                }
                .onFailure { err ->
                    // Fallback to embedded engine presets if remote network fails
                    apiClient.fetchEnginePresets(activeBaseUrl()).onSuccess { local ->
                        val added = store.mergeSubscribedChannels(local)
                        showToast("远程受阻，已从内置库补齐 $added 个活跃频道")
                    }.onFailure {
                        showToast("订阅刷新失败：${err.message}")
                    }
                }
        }
    }

    fun refreshSourceHealth() {
        viewModelScope.launch {
            apiClient.fetchSourceHealth(activeBaseUrl()).onSuccess { list ->
                _sourceHealth.value = list.associateBy { it.channel.lowercase() }
            }
        }
    }

    fun cleanDeadSources() {
        val dead = _sourceHealth.value.values.filter { !it.healthy }.map { it.channel }.toSet()
        if (dead.isEmpty()) {
            showToast("当前所有已探测频道均健康，无需清理")
            return
        }
        val count = store.disableDeadChannels(dead)
        showToast("已自动停用 $count 个连续失效的死源")
    }

    fun syncRuntimeNetworkConfig(proxyUrl: String, tgMirror: String) {
        store.mutate { it.copy(proxyUrl = proxyUrl.trim(), tgMirror = tgMirror.trim()) }
        viewModelScope.launch {
            apiClient.updateRuntimeConfig(activeBaseUrl(), proxyUrl.trim(), tgMirror.trim())
                .onSuccess { showToast("网络与反代配置已热更新生效") }
                .onFailure { showToast("配置已保存（将在下次引擎连接时生效）") }
        }
    }

    override fun onCleared() {
        searchJob?.cancel()
        super.onCleared()
    }
}
