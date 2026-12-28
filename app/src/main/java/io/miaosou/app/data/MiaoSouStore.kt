package io.miaosou.app.data

import android.content.Context
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json
import java.io.File

class MiaoSouStore(context: Context) {
    private val stateFile = File(context.filesDir, "miaosou_state.json")
    private val json = Json {
        ignoreUnknownKeys = true
        encodeDefaults = true
        prettyPrint = false // Compact JSON for faster disk serialization
    }
    private val exportJson = Json {
        ignoreUnknownKeys = true
        encodeDefaults = true
        prettyPrint = true
    }

    private val ioScope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
    private val writeMutex = Mutex()
    @Volatile
    private var pendingPersistJob: Job? = null

    private val _state = MutableStateFlow(loadInitial())
    val state: StateFlow<MiaoSouState> = _state.asStateFlow()

    private fun loadInitial(): MiaoSouState {
        if (!stateFile.exists()) return MiaoSouState()
        return runCatching {
            json.decodeFromString<MiaoSouState>(stateFile.readText())
        }.getOrElse { MiaoSouState() }
    }

    // Debounced, serialized, atomic background disk persistence (zero main-thread blocking!)
    private fun schedulePersist() {
        pendingPersistJob?.cancel()
        pendingPersistJob = ioScope.launch {
            delay(120)
            val snapshot = _state.value
            writeMutex.withLock {
                runCatching {
                    val tmp = File(stateFile.parentFile, "miaosou_state.tmp")
                    tmp.writeText(json.encodeToString(snapshot))
                    if (!tmp.renameTo(stateFile)) {
                        tmp.copyTo(stateFile, overwrite = true)
                        tmp.delete()
                    }
                }
            }
        }
    }

    fun mutate(transform: (MiaoSouState) -> MiaoSouState) {
        _state.update { current -> transform(current) }
        schedulePersist()
    }

    fun addSearchHistory(keyword: String) {
        val kw = keyword.trim()
        if (kw.isEmpty()) return
        mutate { s ->
            val updated = (listOf(kw) + s.searchHistory.filterNot { it.equals(kw, ignoreCase = true) }).take(24)
            s.copy(searchHistory = updated)
        }
    }

    fun clearSearchHistory() = mutate { it.copy(searchHistory = emptyList()) }

    fun addChannelSource(username: String, title: String = "", category: String = "general", isAdult: Boolean = false): Boolean {
        val clean = username.trim().removePrefix("@")
            .removePrefix("https://t.me/s/")
            .removePrefix("https://t.me/")
            .substringBefore("/")
            .trim()
        if (clean.isEmpty()) return false
        var added = false
        mutate { s ->
            if (s.channels.any { it.username.equals(clean, ignoreCase = true) }) {
                s
            } else {
                added = true
                val resolvedCat = if (isAdult) "adult" else category
                s.copy(
                    channels = listOf(
                        ChannelSource(
                            username = clean,
                            title = title.ifBlank { "@$clean" },
                            category = resolvedCat,
                            categories = listOf(resolvedCat),
                            isAdult = isAdult,
                            enabled = true,
                        ),
                    ) + s.channels,
                )
            }
        }
        return added
    }

    fun toggleChannel(username: String) = mutate { s ->
        s.copy(channels = s.channels.map { if (it.username == username) it.copy(enabled = !it.enabled) else it })
    }

    fun removeChannel(username: String) = mutate { s ->
        s.copy(channels = s.channels.filterNot { it.username == username })
    }

    fun mergeSubscribedChannels(incoming: List<ChannelSource>): Int {
        if (incoming.isEmpty()) return 0
        var addedCount = 0
        mutate { s ->
            val existingMap = s.channels.associateBy { it.username.lowercase() }
            val merged = s.channels.toMutableList()
            for (ch in incoming) {
                val key = ch.username.trim().lowercase()
                if (key.isEmpty()) continue
                if (!existingMap.containsKey(key)) {
                    merged.add(ch.copy(enabled = true))
                    addedCount++
                }
            }
            s.copy(channels = merged)
        }
        return addedCount
    }

    fun disableDeadChannels(deadUsernames: Set<String>): Int {
        if (deadUsernames.isEmpty()) return 0
        val lowerDead = deadUsernames.map { it.lowercase() }.toSet()
        var affected = 0
        mutate { s ->
            val next = s.channels.map { ch ->
                if (ch.enabled && lowerDead.contains(ch.username.lowercase())) {
                    affected++
                    ch.copy(enabled = false)
                } else ch
            }
            s.copy(channels = next)
        }
        return affected
    }

    fun blockChannel(channel: String) {
        val clean = channel.trim().removePrefix("@")
        if (clean.isEmpty()) return
        mutate { s ->
            if (s.blockedChannels.any { it.equals(clean, ignoreCase = true) }) s
            else s.copy(blockedChannels = listOf(clean) + s.blockedChannels)
        }
    }

    fun unblockChannel(channel: String) = mutate { s ->
        s.copy(blockedChannels = s.blockedChannels.filterNot { it.equals(channel, ignoreCase = true) })
    }

    fun addBlockedKeyword(keyword: String) {
        val kw = keyword.trim()
        if (kw.isEmpty()) return
        mutate { s ->
            if (s.blockedKeywords.contains(kw)) s
            else s.copy(blockedKeywords = listOf(kw) + s.blockedKeywords)
        }
    }

    fun removeBlockedKeyword(keyword: String) = mutate { s ->
        s.copy(blockedKeywords = s.blockedKeywords.filterNot { it == keyword })
    }

    fun toggleBookmark(card: FoldedCard, folder: String = "默认收藏"): Boolean {
        var nowBookmarked = false
        mutate { s ->
            val exists = s.bookmarks.any { it.id == card.id }
            if (exists) {
                nowBookmarked = false
                s.copy(bookmarks = s.bookmarks.filterNot { it.id == card.id })
            } else {
                nowBookmarked = true
                val folders = if (s.bookmarkFolders.contains(folder)) s.bookmarkFolders else s.bookmarkFolders + folder
                s.copy(
                    bookmarks = listOf(BookmarkItem(id = card.id, folder = folder, card = card)) + s.bookmarks,
                    bookmarkFolders = folders,
                )
            }
        }
        return nowBookmarked
    }

    fun saveBookmarkToFolder(card: FoldedCard, folder: String) {
        val targetFolder = folder.trim().ifEmpty { "默认收藏" }
        mutate { s ->
            val folders = if (s.bookmarkFolders.contains(targetFolder)) s.bookmarkFolders else s.bookmarkFolders + targetFolder
            val filtered = s.bookmarks.filterNot { it.id == card.id }
            s.copy(
                bookmarks = listOf(BookmarkItem(id = card.id, folder = targetFolder, card = card)) + filtered,
                bookmarkFolders = folders,
            )
        }
    }

    fun addBookmarkFolder(name: String) {
        val n = name.trim()
        if (n.isEmpty()) return
        mutate { s ->
            if (s.bookmarkFolders.contains(n)) s else s.copy(bookmarkFolders = s.bookmarkFolders + n)
        }
    }

    fun exportFullBackupJson(): String {
        val s = _state.value
        val bundle = MiaoSouBackupBundle(
            channels = s.channels,
            blockedChannels = s.blockedChannels,
            blockedKeywords = s.blockedKeywords,
            bookmarks = s.bookmarks,
            bookmarkFolders = s.bookmarkFolders,
            tgMirror = s.tgMirror,
            proxyUrl = s.proxyUrl,
        )
        return exportJson.encodeToString(bundle)
    }

    fun importFullBackupJson(rawJson: String, merge: Boolean = true): Result<String> = runCatching {
        val bundle = exportJson.decodeFromString<MiaoSouBackupBundle>(rawJson)
        mutate { s ->
            if (merge) {
                val mergedChannels = (s.channels + bundle.channels)
                    .distinctBy { it.username.lowercase() }
                val mergedBlockedCh = (s.blockedChannels + bundle.blockedChannels)
                    .distinctBy { it.lowercase() }
                val mergedBlockedKw = (s.blockedKeywords + bundle.blockedKeywords).distinct()
                val mergedBookmarks = (bundle.bookmarks + s.bookmarks).distinctBy { it.id }
                val mergedFolders = (s.bookmarkFolders + bundle.bookmarkFolders).distinct()
                s.copy(
                    channels = mergedChannels,
                    blockedChannels = mergedBlockedCh,
                    blockedKeywords = mergedBlockedKw,
                    bookmarks = mergedBookmarks,
                    bookmarkFolders = mergedFolders,
                    tgMirror = bundle.tgMirror.ifBlank { s.tgMirror },
                    proxyUrl = bundle.proxyUrl.ifBlank { s.proxyUrl },
                )
            } else {
                s.copy(
                    channels = bundle.channels.ifEmpty { defaultChannelSources() },
                    blockedChannels = bundle.blockedChannels,
                    blockedKeywords = bundle.blockedKeywords,
                    bookmarks = bundle.bookmarks,
                    bookmarkFolders = bundle.bookmarkFolders.ifEmpty { listOf("默认收藏") },
                    tgMirror = bundle.tgMirror,
                    proxyUrl = bundle.proxyUrl,
                )
            }
        }
        "已同步 ${bundle.channels.size} 个频道源、${bundle.bookmarks.size} 条收藏与 ${bundle.blockedChannels.size + bundle.blockedKeywords.size} 条屏蔽规则"
    }
}
