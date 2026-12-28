package io.miaosou.app.data

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.channels.awaitClose
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.callbackFlow
import kotlinx.coroutines.flow.flowOn
import kotlinx.coroutines.withContext
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import java.io.BufferedReader
import java.io.InputStreamReader
import java.util.concurrent.TimeUnit

sealed interface StreamEvent {
    data class Progress(val data: ProgressEventData) : StreamEvent
    data class Batch(val data: BatchEventData) : StreamEvent
    data class TranslatePatch(val data: TranslatePatchEventData) : StreamEvent
    data class Done(val data: DoneEventData) : StreamEvent
    data class Error(val message: String) : StreamEvent
}

class MiaoSouApiClient {
    private val json = Json {
        ignoreUnknownKeys = true
        encodeDefaults = true
        coerceInputValues = true
    }

    private val client = OkHttpClient.Builder()
        .connectTimeout(10, TimeUnit.SECONDS)
        .readTimeout(45, TimeUnit.SECONDS)
        .writeTimeout(10, TimeUnit.SECONDS)
        .build()

    private val jsonMediaType = "application/json; charset=utf-8".toMediaType()

    suspend fun updateRuntimeConfig(baseUrl: String, proxyUrl: String, tgMirror: String): Result<Unit> =
        withContext(Dispatchers.IO) {
            runCatching {
                val url = "${baseUrl.trimEnd('/')}/api/v2/runtime-config"
                val body = json.encodeToString(RuntimeConfigPayload(proxyUrl = proxyUrl, tgMirror = tgMirror))
                    .toRequestBody(jsonMediaType)
                val req = Request.Builder().url(url).post(body).build()
                client.newCall(req).execute().use { resp ->
                    if (!resp.isSuccessful) error("HTTP ${resp.code}")
                }
            }
        }

    suspend fun clearEngineCache(baseUrl: String): Result<Unit> =
        withContext(Dispatchers.IO) {
            runCatching {
                val req = Request.Builder()
                    .url("${baseUrl.trimEnd('/')}/api/v2/cache/clear")
                    .post("{}".toRequestBody(jsonMediaType))
                    .build()
                client.newCall(req).execute().use { resp ->
                    if (!resp.isSuccessful) error("HTTP ${resp.code}")
                }
            }
        }

    suspend fun fetchEnginePresets(baseUrl: String): Result<List<ChannelSource>> =
        withContext(Dispatchers.IO) {
            runCatching {
                val req = Request.Builder().url("${baseUrl.trimEnd('/')}/api/v2/presets").get().build()
                client.newCall(req).execute().use { resp ->
                    if (!resp.isSuccessful) error("HTTP ${resp.code}")
                    val raw = resp.body?.string().orEmpty()
                    json.decodeFromString<PresetsFileResponse>(raw).channels
                }
            }
        }

    suspend fun pushToRpc(baseUrl: String, payload: RpcPushPayload): Result<String> =
        withContext(Dispatchers.IO) {
            runCatching {
                val url = "${baseUrl.trimEnd('/')}/api/v2/rpc-push"
                val body = json.encodeToString(payload).toRequestBody(jsonMediaType)
                val req = Request.Builder().url(url).post(body).build()
                client.newCall(req).execute().use { resp ->
                    val raw = resp.body?.string().orEmpty()
                    val parsed = runCatching { json.decodeFromString<RpcPushResponse>(raw) }.getOrNull()
                    if (!resp.isSuccessful) {
                        error(parsed?.error?.ifBlank { null } ?: "HTTP ${resp.code}")
                    }
                    parsed?.message?.ifBlank { null } ?: "推送成功"
                }
            }
        }

    suspend fun testTranslation(baseUrl: String, reqBody: TranslateTestRequest): Result<TranslateTestResponse> =
        withContext(Dispatchers.IO) {
            runCatching {
                val url = "${baseUrl.trimEnd('/')}/api/v2/translate-test"
                val body = json.encodeToString(reqBody).toRequestBody(jsonMediaType)
                val req = Request.Builder().url(url).post(body).build()
                client.newCall(req).execute().use { resp ->
                    if (!resp.isSuccessful) error("HTTP ${resp.code}")
                    val raw = resp.body?.string().orEmpty()
                    json.decodeFromString<TranslateTestResponse>(raw)
                }
            }
        }

    suspend fun fetchSourceHealth(baseUrl: String): Result<List<ChannelHealthInfo>> =
        withContext(Dispatchers.IO) {
            runCatching {
                val req = Request.Builder().url("${baseUrl.trimEnd('/')}/api/v2/health/sources").get().build()
                client.newCall(req).execute().use { resp ->
                    if (!resp.isSuccessful) error("HTTP ${resp.code}")
                    val raw = resp.body?.string().orEmpty()
                    json.decodeFromString<SourceHealthResponse>(raw).sources
                }
            }
        }

    suspend fun fetchRemoteSubscription(url: String): Result<List<ChannelSource>> =
        withContext(Dispatchers.IO) {
            runCatching {
                val target = url.trim()
                val candidates = buildList {
                    add(target)
                    if (target.startsWith("https://raw.githubusercontent.com/")) {
                        add("https://ghfast.top/$target")
                    }
                }
                var lastErr: Throwable? = null
                for (u in candidates) {
                    runCatching {
                        val req = Request.Builder().url(u).get().build()
                        client.newCall(req).execute().use { resp ->
                            if (!resp.isSuccessful) error("HTTP ${resp.code}")
                            val raw = resp.body?.string().orEmpty()
                            json.decodeFromString<PresetsFileResponse>(raw).channels
                        }
                    }.onSuccess { return@runCatching it }
                        .onFailure { lastErr = it }
                }
                throw (lastErr ?: IllegalStateException("订阅拉取失败"))
            }
        }

    fun streamSearch(baseUrl: String, payload: StreamRequestPayload): Flow<StreamEvent> = callbackFlow {
        val url = "${baseUrl.trimEnd('/')}/api/v2/stream"
        val reqBody = json.encodeToString(payload).toRequestBody(jsonMediaType)
        val req = Request.Builder()
            .url(url)
            .header("Accept", "text/event-stream")
            .header("Cache-Control", "no-cache")
            .post(reqBody)
            .build()

        val call = client.newCall(req)
        try {
            call.execute().use { resp ->
                if (!resp.isSuccessful) {
                    trySend(StreamEvent.Error("搜索引擎返回 HTTP ${resp.code}"))
                    close()
                    return@callbackFlow
                }
                val source = resp.body?.byteStream()
                if (source == null) {
                    trySend(StreamEvent.Error("空响应体"))
                    close()
                    return@callbackFlow
                }
                val reader = BufferedReader(InputStreamReader(source, Charsets.UTF_8))
                var currentEvent = ""
                val dataBuf = StringBuilder()

                fun dispatchEvent() {
                    if (dataBuf.isEmpty()) return
                    val raw = dataBuf.toString().trim()
                    dataBuf.setLength(0)
                    when (currentEvent) {
                        "progress" -> runCatching {
                            json.decodeFromString<ProgressEventData>(raw)
                        }.onSuccess { trySend(StreamEvent.Progress(it)) }

                        "batch" -> runCatching {
                            json.decodeFromString<BatchEventData>(raw)
                        }.onSuccess { trySend(StreamEvent.Batch(it)) }

                        "translate_patch" -> runCatching {
                            json.decodeFromString<TranslatePatchEventData>(raw)
                        }.onSuccess { trySend(StreamEvent.TranslatePatch(it)) }

                        "done" -> runCatching {
                            json.decodeFromString<DoneEventData>(raw)
                        }.onSuccess { trySend(StreamEvent.Done(it)) }
                    }
                    currentEvent = ""
                }

                while (true) {
                    val line = reader.readLine() ?: break
                    when {
                        line.isEmpty() -> dispatchEvent()
                        line.startsWith("event:") -> currentEvent = line.removePrefix("event:").trim()
                        line.startsWith("data:") -> {
                            if (dataBuf.isNotEmpty()) dataBuf.append('\n')
                            dataBuf.append(line.removePrefix("data:").trim())
                        }
                    }
                }
                dispatchEvent()
            }
        } catch (e: Exception) {
            if (!call.isCanceled()) {
                trySend(StreamEvent.Error(e.message ?: "网络连接中断"))
            }
        } finally {
            close()
        }

        awaitClose { call.cancel() }
    }.flowOn(Dispatchers.IO)
}
