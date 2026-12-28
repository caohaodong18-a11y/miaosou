package io.miaosou.app.engine

import android.content.Context
import android.net.ConnectivityManager
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.withContext
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import java.io.File
import java.util.concurrent.TimeUnit

enum class EngineStatus(val label: String) {
    STOPPED("未启动"),
    STARTING("启动中"),
    READY("本地引擎就绪"),
    REMOTE("远程后端模式"),
    ERROR("引擎异常"),
}

class EngineProcessManager(private val context: Context) {
    companion object {
        const val LOCAL_PORT = 18868
        const val LOCAL_BASE_URL = "http://127.0.0.1:$LOCAL_PORT"
        const val EXPECTED_ENGINE_VERSION = "1.4.0-miaosou"
    }

    private var process: Process? = null
    private val _status = MutableStateFlow(EngineStatus.STOPPED)
    val status: StateFlow<EngineStatus> = _status.asStateFlow()

    private val _lastError = MutableStateFlow<String?>(null)
    val lastError: StateFlow<String?> = _lastError.asStateFlow()

    private val probeClient = OkHttpClient.Builder()
        .connectTimeout(1, TimeUnit.SECONDS)
        .readTimeout(2, TimeUnit.SECONDS)
        .build()

    suspend fun ensureStarted(proxyUrl: String = "", tgMirror: String = "") = withContext(Dispatchers.IO) {
        val currentVer = probeHealthVersion()
        if (currentVer == EXPECTED_ENGINE_VERSION) {
            _status.value = EngineStatus.READY
            return@withContext
        }
        if (currentVer != null) {
            // An older engine binary survived app overwrite install; request graceful shutdown before restarting
            requestGracefulShutdown()
            delay(350)
        }
        _status.value = EngineStatus.STARTING
        _lastError.value = null

        val binFile = File(context.applicationInfo.nativeLibraryDir, "libmiaosou_engine.so")
        if (!binFile.exists()) {
            _status.value = EngineStatus.ERROR
            _lastError.value = "未找到内嵌引擎二进制 (${binFile.name})，可切换远程后端"
            return@withContext
        }

        runCatching {
            process?.destroy()
            val cacheDir = File(context.cacheDir, "miaosou_cache").apply { mkdirs() }
            val pb = ProcessBuilder(binFile.absolutePath)
                .directory(cacheDir)
                .redirectErrorStream(true)

            val env = pb.environment()
            env["PORT"] = LOCAL_PORT.toString()
            env["CACHE_PATH"] = cacheDir.absolutePath
            env["CACHE_MAX_SIZE_MB"] = "64"
            env["GOMEMLIMIT"] = "180MiB"
            env["GIN_MODE"] = "release"
            env["SSL_CERT_DIR"] = "/apex/com.android.conscrypt/cacerts:/system/etc/security/cacerts"
            env["ASYNC_PLUGIN_ENABLED"] = "true"
            env["ENABLED_PLUGINS"] = "488run,5266ys,aipan,btbtlb,buerchen,cldi,clmao,clxiong,cyg,diduan,djgou,duanjuw,duoduo,dy4k,dygang,dyyj,dyyjpro,erxiaopan,feikuai,gaoqing888,gying,haitunsou,hdmoli,hjzhencai,huban,hunhepan,ikantv,jsnoteclub,jutoushe,kkv,kpkuang,labi,leso,libvio,lingjisp,lou1,meitizy,melost,miosou,muou,nsgame,nyaa,ouge,pan365,panlian,pansearch,qiwei,qqpd,quark4k,quarkres,quarksoo,quarktv,rrbt,shandian,sopanya,sousou,susu,thepiratebay,ting77,u3c3,wanou,weibo,woniu,xb6v,xdpan,xiaokupan,xiaoyu,xiaozhang,yingso,yulinshufa,yunso,yunsou,zhizhen,zlxapp,zxzj"
            val sysDns = resolveSystemDnsServers()
            if (sysDns.isNotBlank()) {
                env["MIAOSOU_DNS"] = sysDns
            }
            if (proxyUrl.isNotBlank()) {
                env["MIAOSOU_PROXY"] = proxyUrl
                env["PROXY"] = proxyUrl
            }
            if (tgMirror.isNotBlank()) {
                env["MIAOSOU_TG_MIRROR"] = tgMirror
            }

            process = pb.start()

            // Poll health endpoint up to 8 seconds
            repeat(32) {
                if (isHealthy()) {
                    _status.value = EngineStatus.READY
                    return@withContext
                }
                delay(250)
            }
            _status.value = EngineStatus.ERROR
            _lastError.value = "本地引擎启动超时"
        }.onFailure { err ->
            _status.value = EngineStatus.ERROR
            _lastError.value = err.message ?: "启动失败"
        }
    }

    fun setRemoteMode() {
        stop()
        _status.value = EngineStatus.REMOTE
    }

    fun stop() {
        runCatching { process?.destroy() }
        process = null
        if (_status.value != EngineStatus.REMOTE) {
            _status.value = EngineStatus.STOPPED
        }
    }

    private fun resolveSystemDnsServers(): String = runCatching {
        val cm = context.getSystemService(Context.CONNECTIVITY_SERVICE) as? ConnectivityManager
            ?: return@runCatching ""
        val active = cm.activeNetwork ?: return@runCatching ""
        val lp = cm.getLinkProperties(active) ?: return@runCatching ""
        lp.dnsServers.mapNotNull { it.hostAddress?.substringBefore('%') }.distinct().joinToString(",")
    }.getOrDefault("")

    private fun isHealthy(): Boolean = probeHealthVersion() != null

    private fun probeHealthVersion(): String? = runCatching {
        val req = Request.Builder().url("$LOCAL_BASE_URL/api/v2/health").get().build()
        probeClient.newCall(req).execute().use { resp ->
            if (!resp.isSuccessful) return@runCatching null
            val body = resp.body?.string().orEmpty()
            val match = Regex(""""version"\s*:\s*"([^"]+)"""").find(body)
            match?.groupValues?.getOrNull(1) ?: "unknown"
        }
    }.getOrNull()

    private fun requestGracefulShutdown() {
        runCatching {
            val req = Request.Builder()
                .url("$LOCAL_BASE_URL/api/v2/shutdown")
                .post("".toRequestBody(null))
                .build()
            probeClient.newCall(req).execute().close()
        }
    }
}
