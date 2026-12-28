package io.miaosou.app.ui

import android.app.Application
import androidx.lifecycle.AndroidViewModel
import androidx.lifecycle.viewModelScope
import io.miaosou.app.MiaoSouApplication
import io.miaosou.app.data.AdultMode
import io.miaosou.app.data.DoneEventData
import io.miaosou.app.data.FoldedCard
import io.miaosou.app.data.ProgressEventData
import io.miaosou.app.data.SearchMode
import io.miaosou.app.data.StreamEvent
import io.miaosou.app.data.StreamRequestPayload
import io.miaosou.app.engine.EngineProcessManager
import io.miaosou.app.engine.EngineStatus
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

data class SearchUiState(
    val query: String = "",
    val mode: SearchMode = SearchMode.PAN,
    val adultMode: AdultMode = AdultMode.OFF,
    val selectedCloudFilter: String = "all",
    val isSearching: Boolean = false,
    val progress: ProgressEventData? = null,
    val doneInfo: DoneEventData? = null,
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

    private val _toastMessage = MutableStateFlow<String?>(null)
    val toastMessage: StateFlow<String?> = _toastMessage.asStateFlow()

    private var searchJob: Job? = null

    init {
        bootEngineIfNeeded()
    }

    fun bootEngineIfNeeded() {
        val s = store.state.value
        if (s.useRemoteBackend && s.remoteBackendUrl.isNotBlank()) {
            engineManager.setRemoteMode()
        } else {
            viewModelScope.launch {
                engineManager.ensureStarted(proxyUrl = s.proxyUrl, tgMirror = s.tgMirror)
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
        _searchUi.update { it.copy(mode = mode, selectedCloudFilter = "all") }
        if (_searchUi.value.query.isNotBlank()) {
            executeSearch()
        }
    }

    fun setAdultMode(mode: AdultMode) {
        _searchUi.update { it.copy(adultMode = mode) }
        showToast(mode.shortHint)
        if (_searchUi.value.query.isNotBlank()) {
            executeSearch()
        }
    }

    fun setCloudFilter(filter: String) {
        _searchUi.update { it.copy(selectedCloudFilter = filter) }
    }

    fun executeSearch(overrideQuery: String? = null) {
        val kw = (overrideQuery ?: _searchUi.value.query).trim()
        if (kw.isEmpty()) return
        if (overrideQuery != null) {
            _searchUi.update { it.copy(query = kw) }
        }

        // Only save history when not in adult-only mode for extra discretion
        if (_searchUi.value.adultMode != AdultMode.ONLY) {
            store.addSearchHistory(kw)
        }

        searchJob?.cancel()
        searchJob = viewModelScope.launch {
            val s = store.state.value
            if (!s.useRemoteBackend && engineManager.status.value != EngineStatus.READY) {
                engineManager.ensureStarted(proxyUrl = s.proxyUrl, tgMirror = s.tgMirror)
            }

            _searchUi.update {
                it.copy(
                    isSearching = true,
                    errorMessage = null,
                    doneInfo = null,
                    progress = ProgressEventData(done = 0, total = 1, stage = "连接引擎…"),
                    cards = emptyList(),
                )
            }

            val regularChannels = s.channels.filter { !it.isAdult && it.enabled }.map { it.username }
            val adultChannels = s.channels.filter { it.isAdult && it.enabled }.map { it.username }
            val currentUi = _searchUi.value

            val payload = StreamRequestPayload(
                kw = kw,
                mode = currentUi.mode.apiValue,
                adultMode = currentUi.adultMode.apiValue,
                channels = regularChannels,
                adultChannels = adultChannels,
                pluginsEnabled = s.pluginsEnabled,
                blockedChannels = s.blockedChannels,
                blockedKeywords = s.blockedKeywords,
                tgMirror = s.tgMirror,
                proxyUrl = s.proxyUrl,
            )

            val cardMap = LinkedHashMap<String, FoldedCard>()

            apiClient.streamSearch(activeBaseUrl(), payload).collect { ev ->
                when (ev) {
                    is StreamEvent.Progress -> {
                        _searchUi.update { it.copy(progress = ev.data) }
                    }
                    is StreamEvent.Batch -> {
                        for (card in ev.data.cards) {
                            cardMap[card.id] = card
                        }
                        val sorted = cardMap.values.sortedByDescending { it.score }
                        _searchUi.update { it.copy(cards = sorted) }
                    }
                    is StreamEvent.Done -> {
                        _searchUi.update { it.copy(isSearching = false, doneInfo = ev.data) }
                    }
                    is StreamEvent.Error -> {
                        _searchUi.update { it.copy(isSearching = false, errorMessage = ev.message) }
                    }
                }
            }
            _searchUi.update { it.copy(isSearching = false) }
        }
    }

    fun cancelSearch() {
        searchJob?.cancel()
        _searchUi.update { it.copy(isSearching = false) }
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
