package io.miaosou.app.ui.screens

import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import io.miaosou.app.data.AccentPalettePreset
import io.miaosou.app.data.ThemeMode
import io.miaosou.app.data.TranslatorMode
import io.miaosou.app.ui.MiaoSouViewModel
import io.miaosou.app.ui.theme.MiaoTheme
import io.miaosou.app.ui.theme.StickerCard
import io.miaosou.app.ui.theme.ZineFilterPill

@OptIn(ExperimentalLayoutApi::class)
@Composable
fun SettingsScreen(vm: MiaoSouViewModel, isWide: Boolean) {
    val c = MiaoTheme.colors
    val context = LocalContext.current
    val state by vm.appState.collectAsState()
    val engineStatus by vm.engineStatus.collectAsState()
    val engineError by vm.engineError.collectAsState()

    var remoteUrlInput by remember(state.remoteBackendUrl) { mutableStateOf(state.remoteBackendUrl) }
    var proxyInput by remember(state.proxyUrl) { mutableStateOf(state.proxyUrl) }
    var mirrorInput by remember(state.tgMirror) { mutableStateOf(state.tgMirror) }
    var subUrlInput by remember(state.subscriptionUrl) { mutableStateOf(state.subscriptionUrl) }
    var transMode by remember(state.translatorMode) { mutableStateOf(state.translatorMode) }
    var transBaseUrl by remember(state.translatorBaseUrl) { mutableStateOf(state.translatorBaseUrl) }
    var transApiKey by remember(state.translatorApiKey) { mutableStateOf(state.translatorApiKey) }
    var transModel by remember(state.translatorModel) { mutableStateOf(state.translatorModel) }
    var transResults by remember(state.translateResults) { mutableStateOf(state.translateResults) }
    var transTestOutput by remember { mutableStateOf<String?>(null) }
    var rpcType by remember(state.rpcClientType) { mutableStateOf(state.rpcClientType) }
    var rpcEndpoint by remember(state.rpcEndpoint) { mutableStateOf(state.rpcEndpoint) }
    var rpcSecret by remember(state.rpcSecret) { mutableStateOf(state.rpcSecret) }
    var rpcUser by remember(state.rpcUsername) { mutableStateOf(state.rpcUsername) }
    var rpcPass by remember(state.rpcPassword) { mutableStateOf(state.rpcPassword) }

    val exportFileLauncher = rememberLauncherForActivityResult(
        contract = ActivityResultContracts.CreateDocument("application/json"),
    ) { uri ->
        if (uri != null) {
            runCatching {
                context.contentResolver.openOutputStream(uri)?.use { out ->
                    out.write(vm.store.exportFullBackupJson().toByteArray(Charsets.UTF_8))
                }
            }.onSuccess { vm.showToast("已导出全量配置包 JSON") }
                .onFailure { vm.showToast("导出失败: ${it.message}") }
        }
    }

    val importFileLauncher = rememberLauncherForActivityResult(
        contract = ActivityResultContracts.OpenDocument(),
    ) { uri ->
        if (uri != null) {
            runCatching {
                context.contentResolver.openInputStream(uri)?.bufferedReader(Charsets.UTF_8)?.use { it.readText() } ?: ""
            }.onSuccess { raw ->
                vm.store.importFullBackupJson(raw, merge = true)
                    .onSuccess { vm.showToast(it) }
                    .onFailure { vm.showToast("配置包格式错误: ${it.message}") }
            }
        }
    }

    LazyColumn(
        modifier = Modifier
            .fillMaxSize()
            .padding(horizontal = if (isWide) 22.dp else 14.dp, vertical = 10.dp),
        verticalArrangement = Arrangement.spacedBy(12.dp),
        contentPadding = PaddingValues(bottom = 28.dp),
    ) {
        item {
            Text("设置 & 双端同步", color = c.inkPrimary, fontSize = 22.sp, fontWeight = FontWeight.Black)
        }

        // 1. Visual Theme (Nekoview Zine Heritage)
        item {
            StickerCard(modifier = Modifier.fillMaxWidth()) {
                Column(modifier = Modifier.padding(14.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                    Text("视觉美学（喵映同源 Zine 体系）", color = c.inkPrimary, fontWeight = FontWeight.ExtraBold)
                    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                        ThemeMode.entries.forEach { tm ->
                            ZineFilterPill(
                                label = tm.label,
                                selected = state.themeMode == tm,
                                onClick = { vm.store.mutate { it.copy(themeMode = tm) } },
                            )
                        }
                    }
                    Text("强调色预设", color = c.inkSecondary, fontSize = 12.sp, fontWeight = FontWeight.Bold)
                    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                        AccentPalettePreset.entries.forEach { preset ->
                            ZineFilterPill(
                                label = preset.label,
                                selected = state.accentPreset == preset,
                                onClick = { vm.store.mutate { it.copy(accentPreset = preset) } },
                            )
                        }
                    }
                }
            }
        }

        // 2. Dual-Mode Engine & PanSou Plugins
        item {
            StickerCard(modifier = Modifier.fillMaxWidth()) {
                Column(modifier = Modifier.padding(14.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                    Text("搜索引擎与双模后端", color = c.inkPrimary, fontWeight = FontWeight.ExtraBold)
                    Text(
                        text = "当前状态：${engineStatus.label}${if (!engineError.isNullOrBlank()) " ($engineError)" else ""}",
                        color = c.inkSecondary,
                        fontSize = 12.5.sp,
                    )
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.SpaceBetween,
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        Column(modifier = Modifier.weight(1f)) {
                            Text("18+ 成人卡片配图防社死模糊", color = c.inkPrimary, fontWeight = FontWeight.Bold, fontSize = 13.5.sp)
                            Text("开启后 18+ 卡片缩略图默认高斯模糊，点图片或进详情才清晰显示", color = c.inkMuted, fontSize = 11.5.sp)
                        }
                        Switch(
                            checked = state.blurAdultImages,
                            onCheckedChange = { blur -> vm.store.mutate { it.copy(blurAdultImages = blur) } },
                        )
                    }
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.SpaceBetween,
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        Column(modifier = Modifier.weight(1f)) {
                            Text("严格关键词相关性过滤", color = c.inkPrimary, fontWeight = FontWeight.Bold, fontSize = 13.5.sp)
                            Text("自动剔除标题和正文完全不含关键词的无关杂贴", color = c.inkMuted, fontSize = 11.5.sp)
                        }
                        Switch(
                            checked = state.strictMatch,
                            onCheckedChange = { strict -> vm.store.mutate { it.copy(strictMatch = strict) } },
                        )
                    }
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.SpaceBetween,
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        Column(modifier = Modifier.weight(1f)) {
                            Text("启用 PanSou 第三方资源插件", color = c.inkPrimary, fontWeight = FontWeight.Bold, fontSize = 13.5.sp)
                            Text("网盘模式下按梯队调度全部 75 个内置插件（仅成人模式下自动停用）", color = c.inkMuted, fontSize = 11.5.sp)
                        }
                        Switch(
                            checked = state.pluginsEnabled,
                            onCheckedChange = { enabled -> vm.store.mutate { it.copy(pluginsEnabled = enabled) } },
                        )
                    }
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.SpaceBetween,
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        Column(modifier = Modifier.weight(1f)) {
                            Text("切换为远程后端服务", color = c.inkPrimary, fontWeight = FontWeight.Bold, fontSize = 13.5.sp)
                            Text("关闭则运行 APK 内嵌本地 Go 引擎，无需服务器", color = c.inkMuted, fontSize = 11.5.sp)
                        }
                        Switch(
                            checked = state.useRemoteBackend,
                            onCheckedChange = { remote ->
                                vm.store.mutate { it.copy(useRemoteBackend = remote) }
                                vm.bootEngineIfNeeded()
                            },
                        )
                    }
                    if (state.useRemoteBackend) {
                        OutlinedTextField(
                            value = remoteUrlInput,
                            onValueChange = { remoteUrlInput = it },
                            label = { Text("远程喵搜 / PanSou 地址") },
                            placeholder = { Text("http://192.168.1.10:18868") },
                            singleLine = true,
                            modifier = Modifier.fillMaxWidth(),
                        )
                        Button(
                            onClick = {
                                vm.store.mutate { it.copy(remoteBackendUrl = remoteUrlInput.trim()) }
                                vm.bootEngineIfNeeded()
                                vm.showToast("已保存远程后端地址")
                            },
                            colors = ButtonDefaults.buttonColors(containerColor = c.accentPrimary, contentColor = c.onAccentPrimary),
                        ) {
                            Text("保存并应用远程后端", fontWeight = FontWeight.Black)
                        }
                    } else {
                        OutlinedButton(onClick = { vm.bootEngineIfNeeded() }) {
                            Text("重启/检查本地内嵌引擎", color = c.inkPrimary, fontWeight = FontWeight.Bold)
                        }
                    }
                }
            }
        }

        // 2.5 High-Quality AI Translation & Multi-Language Search
        item {
            StickerCard(modifier = Modifier.fillMaxWidth()) {
                Column(modifier = Modifier.padding(14.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text("高质量翻译引擎（拒绝机翻）", color = c.inkPrimary, fontWeight = FontWeight.ExtraBold)
                    Text(
                        text = "配置任意 OpenAI 兼容接口（如硅基流动/智谱免费模型/DeepSeek/自建中转）即可开启 AI 语境精翻，保留软件名、版本号、破解组与番号不乱翻；未填 Key 自动启用术语保护免费兜底。",
                        color = c.inkMuted,
                        fontSize = 11.5.sp,
                    )
                    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                        TranslatorMode.entries.forEach { m ->
                            ZineFilterPill(
                                label = m.label,
                                selected = transMode == m,
                                onClick = { transMode = m },
                            )
                        }
                    }
                    Text(transMode.desc, color = c.inkSecondary, fontSize = 11.5.sp)
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.SpaceBetween,
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        Column(modifier = Modifier.weight(1f)) {
                            Text("自动将外文结果译成中文", color = c.inkPrimary, fontWeight = FontWeight.Bold, fontSize = 13.5.sp)
                            Text("卡片保留原文，随时一键切换「译文 / 原文」", color = c.inkMuted, fontSize = 11.5.sp)
                        }
                        Switch(
                            checked = transResults,
                            onCheckedChange = { transResults = it },
                        )
                    }
                    if (transMode == TranslatorMode.AUTO || transMode == TranslatorMode.LLM) {
                        Text("一键填入常用 API 预设", color = c.inkSecondary, fontSize = 12.sp, fontWeight = FontWeight.Bold)
                        FlowRow(horizontalArrangement = Arrangement.spacedBy(6.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                            ZineFilterPill(
                                label = "硅基流动(免费Qwen)",
                                selected = transBaseUrl.contains("siliconflow"),
                                onClick = {
                                    transBaseUrl = "https://api.siliconflow.cn/v1"
                                    transModel = "Qwen/Qwen2.5-7B-Instruct"
                                },
                            )
                            ZineFilterPill(
                                label = "智谱(免费GLM-4)",
                                selected = transBaseUrl.contains("bigmodel.cn"),
                                onClick = {
                                    transBaseUrl = "https://open.bigmodel.cn/api/paas/v4"
                                    transModel = "glm-4-flash"
                                },
                            )
                            ZineFilterPill(
                                label = "DeepSeek",
                                selected = transBaseUrl.contains("deepseek"),
                                onClick = {
                                    transBaseUrl = "https://api.deepseek.com/v1"
                                    transModel = "deepseek-chat"
                                },
                            )
                        }
                        OutlinedTextField(
                            value = transBaseUrl,
                            onValueChange = { transBaseUrl = it },
                            label = { Text("OpenAI 兼容 Base URL") },
                            placeholder = { Text("https://api.siliconflow.cn/v1") },
                            singleLine = true,
                            modifier = Modifier.fillMaxWidth(),
                        )
                        OutlinedTextField(
                            value = transApiKey,
                            onValueChange = { transApiKey = it },
                            label = { Text("API Key（留空自动回退免费翻译）") },
                            placeholder = { Text("sk-...") },
                            singleLine = true,
                            modifier = Modifier.fillMaxWidth(),
                        )
                        OutlinedTextField(
                            value = transModel,
                            onValueChange = { transModel = it },
                            label = { Text("模型名称") },
                            placeholder = { Text("Qwen/Qwen2.5-7B-Instruct") },
                            singleLine = true,
                            modifier = Modifier.fillMaxWidth(),
                        )
                    }
                    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                        Button(
                            onClick = {
                                vm.saveTranslatorConfig(transMode, transBaseUrl, transApiKey, transModel, transResults)
                            },
                            colors = ButtonDefaults.buttonColors(containerColor = c.accentPrimary, contentColor = c.onAccentPrimary),
                        ) {
                            Text("保存翻译配置", fontWeight = FontWeight.Black)
                        }
                        OutlinedButton(
                            onClick = {
                                transTestOutput = "正在实测翻译效果…"
                                vm.testTranslator(transMode, transBaseUrl, transApiKey, transModel) { msg ->
                                    transTestOutput = msg
                                }
                            },
                        ) {
                            Text("实测翻译效果", color = c.inkPrimary, fontWeight = FontWeight.Bold)
                        }
                    }
                    if (!transTestOutput.isNullOrBlank()) {
                        Text(
                            text = transTestOutput!!,
                            color = c.inkSecondary,
                            fontSize = 12.sp,
                            lineHeight = 18.sp,
                        )
                    }
                }
            }
        }

        // 2.8 Remote Offline Downloader RPC (Aria2 / qBittorrent)
        item {
            StickerCard(modifier = Modifier.fillMaxWidth()) {
                Column(modifier = Modifier.padding(14.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text("远程离线下载器（Aria2 / qBittorrent）", color = c.inkPrimary, fontWeight = FontWeight.ExtraBold)
                    Text("配置后，磁力/直链行点「云推送」图标即可一键发送给家中 NAS / 电脑离线下载", color = c.inkMuted, fontSize = 11.5.sp)
                    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        ZineFilterPill(
                            label = "Aria2 JSON-RPC",
                            selected = rpcType == "aria2",
                            onClick = { rpcType = "aria2" },
                        )
                        ZineFilterPill(
                            label = "qBittorrent WebUI",
                            selected = rpcType == "qbittorrent",
                            onClick = { rpcType = "qbittorrent" },
                        )
                    }
                    OutlinedTextField(
                        value = rpcEndpoint,
                        onValueChange = { rpcEndpoint = it },
                        label = { Text(if (rpcType == "aria2") "Aria2 RPC 地址" else "qBittorrent WebUI 地址") },
                        placeholder = { Text(if (rpcType == "aria2") "http://192.168.1.10:6800/jsonrpc" else "http://192.168.1.10:8080") },
                        singleLine = true,
                        modifier = Modifier.fillMaxWidth(),
                    )
                    if (rpcType == "aria2") {
                        OutlinedTextField(
                            value = rpcSecret,
                            onValueChange = { rpcSecret = it },
                            label = { Text("RPC Secret 密钥（可选）") },
                            singleLine = true,
                            modifier = Modifier.fillMaxWidth(),
                        )
                    } else {
                        OutlinedTextField(
                            value = rpcUser,
                            onValueChange = { rpcUser = it },
                            label = { Text("qBittorrent 用户名") },
                            singleLine = true,
                            modifier = Modifier.fillMaxWidth(),
                        )
                        OutlinedTextField(
                            value = rpcPass,
                            onValueChange = { rpcPass = it },
                            label = { Text("qBittorrent 密码") },
                            singleLine = true,
                            modifier = Modifier.fillMaxWidth(),
                        )
                    }
                    Button(
                        onClick = { vm.saveRpcConfig(rpcType, rpcEndpoint, rpcSecret, rpcUser, rpcPass) },
                        colors = ButtonDefaults.buttonColors(containerColor = c.accentPrimary, contentColor = c.onAccentPrimary),
                    ) {
                        Text("保存离线下载配置", fontWeight = FontWeight.Black)
                    }
                }
            }
        }

        // 3. Proxy & t.me Mirror
        item {
            StickerCard(modifier = Modifier.fillMaxWidth()) {
                Column(modifier = Modifier.padding(14.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text("网络代理与 t.me 反代", color = c.inkPrimary, fontWeight = FontWeight.ExtraBold)
                    Text("留空默认跟随系统 VPN；也可手动填本地代理或自建 Cloudflare 反代域名", color = c.inkMuted, fontSize = 11.5.sp)
                    OutlinedTextField(
                        value = proxyInput,
                        onValueChange = { proxyInput = it },
                        label = { Text("HTTP / SOCKS5 代理（可选）") },
                        placeholder = { Text("http://127.0.0.1:7890 或 socks5://127.0.0.1:7891") },
                        singleLine = true,
                        modifier = Modifier.fillMaxWidth(),
                    )
                    OutlinedTextField(
                        value = mirrorInput,
                        onValueChange = { mirrorInput = it },
                        label = { Text("自定义 t.me 反代域名（可选）") },
                        placeholder = { Text("https://t.me") },
                        singleLine = true,
                        modifier = Modifier.fillMaxWidth(),
                    )
                    Button(
                        onClick = { vm.syncRuntimeNetworkConfig(proxyInput, mirrorInput) },
                        colors = ButtonDefaults.buttonColors(containerColor = c.accentPrimary, contentColor = c.onAccentPrimary),
                    ) {
                        Text("热更新网络配置", fontWeight = FontWeight.Black)
                    }
                }
            }
        }

        // 3.5 Remote Channel Subscription (1-click refresh without reinstalling APK)
        item {
            StickerCard(modifier = Modifier.fillMaxWidth()) {
                Column(modifier = Modifier.padding(14.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text("远程活跃频道订阅源", color = c.inkPrimary, fontWeight = FontWeight.ExtraBold)
                    Text("默认指向喵搜 GitHub 仓库的实测活跃频道清单，点一下即可热更新，无需重装 APK", color = c.inkMuted, fontSize = 11.5.sp)
                    OutlinedTextField(
                        value = subUrlInput,
                        onValueChange = { subUrlInput = it },
                        label = { Text("订阅源 JSON URL") },
                        singleLine = true,
                        modifier = Modifier.fillMaxWidth(),
                    )
                    Button(
                        onClick = { vm.refreshRemoteSubscription(subUrlInput) },
                        colors = ButtonDefaults.buttonColors(containerColor = c.accentPrimary, contentColor = c.onAccentPrimary),
                    ) {
                        Text("立即拉取并合并最新活跃源", fontWeight = FontWeight.Black)
                    }
                }
            }
        }

        // 4. Full-Config JSON Sync (Tablet <-> Phone)
        item {
            StickerCard(modifier = Modifier.fillMaxWidth(), showTape = true) {
                Column(modifier = Modifier.padding(14.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text("平板 ↔ 手机全量配置同步", color = c.inkPrimary, fontWeight = FontWeight.ExtraBold)
                    Text(
                        text = "包含所有频道源（常规 + 成人隔离）、屏蔽词/黑名单、收藏夹及反代设置，一键导入自动合并去重。",
                        color = c.inkSecondary,
                        fontSize = 12.sp,
                    )
                    Spacer(Modifier.height(2.dp))
                    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                        Button(
                            onClick = { exportFileLauncher.launch("miaosou_backup.json") },
                            colors = ButtonDefaults.buttonColors(containerColor = c.accentPrimary, contentColor = c.onAccentPrimary),
                        ) {
                            Text("导出 JSON 文件", fontWeight = FontWeight.Black)
                        }
                        OutlinedButton(onClick = { importFileLauncher.launch(arrayOf("application/json", "*/*")) }) {
                            Text("导入 JSON 文件", color = c.inkPrimary, fontWeight = FontWeight.Bold)
                        }
                        OutlinedButton(
                            onClick = {
                                val cm = context.getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
                                cm.setPrimaryClip(ClipData.newPlainText("MiaoSouBackup", vm.store.exportFullBackupJson()))
                                vm.showToast("已复制全量配置 JSON 到剪贴板")
                            },
                        ) {
                            Text("复制配置到剪贴板", color = c.inkPrimary, fontWeight = FontWeight.Bold)
                        }
                        OutlinedButton(
                            onClick = {
                                val cm = context.getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
                                val text = cm.primaryClip?.getItemAt(0)?.coerceToText(context)?.toString().orEmpty()
                                if (text.isBlank()) {
                                    vm.showToast("剪贴板为空")
                                } else {
                                    vm.store.importFullBackupJson(text, merge = true)
                                        .onSuccess { vm.showToast(it) }
                                        .onFailure { vm.showToast("剪贴板内容不是有效的喵搜配置 JSON") }
                                }
                            },
                        ) {
                            Text("从剪贴板导入", color = c.inkPrimary, fontWeight = FontWeight.Bold)
                        }
                    }
                }
            }
        }
    }
}
