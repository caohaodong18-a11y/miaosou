package io.miaosou.app.ui.screens

import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.content.Intent
import android.net.Uri
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.expandVertically
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.shrinkVertically
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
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
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.grid.GridCells
import androidx.compose.foundation.lazy.grid.GridItemSpan
import androidx.compose.foundation.lazy.grid.LazyVerticalGrid
import androidx.compose.foundation.lazy.grid.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.AddCircleOutline
import androidx.compose.material.icons.rounded.Block
import androidx.compose.material.icons.rounded.Bookmark
import androidx.compose.material.icons.rounded.BookmarkBorder
import androidx.compose.material.icons.rounded.Close
import androidx.compose.material.icons.rounded.CloudUpload
import androidx.compose.material.icons.rounded.ContentCopy
import androidx.compose.material.icons.rounded.ExpandLess
import androidx.compose.material.icons.rounded.ExpandMore
import androidx.compose.material.icons.rounded.Explore
import androidx.compose.material.icons.rounded.Folder
import androidx.compose.material.icons.rounded.Info
import androidx.compose.material.icons.rounded.OpenInNew
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material.icons.rounded.Search
import androidx.compose.material.icons.rounded.Send
import androidx.compose.material.icons.rounded.Stop
import androidx.compose.material.icons.rounded.Visibility
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.rememberModalBottomSheetState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.blur
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.window.Dialog
import androidx.compose.ui.window.DialogProperties
import coil3.compose.AsyncImage
import io.miaosou.app.data.AdultMode
import io.miaosou.app.data.FoldedCard
import io.miaosou.app.data.ResourceLink
import io.miaosou.app.data.SearchCategory
import io.miaosou.app.data.SearchLanguage
import io.miaosou.app.data.SearchMode
import io.miaosou.app.data.SortOrder
import io.miaosou.app.engine.EngineStatus
import io.miaosou.app.ui.MiaoSouViewModel
import io.miaosou.app.ui.theme.MiaoTheme
import io.miaosou.app.ui.theme.StickerCard
import io.miaosou.app.ui.theme.TriStateAdultButton
import io.miaosou.app.ui.theme.ZineFilterPill

private val cloudFilterOptions = listOf(
    "all" to "全部",
    "quark" to "夸克",
    "aliyun" to "阿里",
    "baidu" to "百度",
    "115" to "115",
    "uc" to "UC",
    "123" to "123盘",
    "tianyi" to "天翼",
    "xunlei" to "迅雷",
    "pikpak" to "PikPak",
    "gofile" to "Gofile",
    "pixeldrain" to "Pixeldrain",
    "mega" to "MEGA",
    "magnet" to "磁力",
    "github" to "GitHub",
    "direct" to "直链",
)

@OptIn(ExperimentalLayoutApi::class, ExperimentalMaterial3Api::class)
@Composable
fun SearchScreen(vm: MiaoSouViewModel, isWide: Boolean) {
    val c = MiaoTheme.colors
    val context = LocalContext.current
    val keyboard = LocalSoftwareKeyboardController.current

    val appState by vm.appState.collectAsState()
    val ui by vm.searchUi.collectAsState()
    val engineStatus by vm.engineStatus.collectAsState()

    var longPressedCard by remember { mutableStateOf<FoldedCard?>(null) }
    var detailCard by remember { mutableStateOf<FoldedCard?>(null) }
    var folderPickCard by remember { mutableStateOf<FoldedCard?>(null) }
    var lightboxImageUrl by remember { mutableStateOf<String?>(null) }

    val bookmarkedIds = remember(appState.bookmarks) { appState.bookmarks.map { it.id }.toSet() }

    val siteCounts = remember(ui.cards) {
        ui.cards.groupingBy { cardSiteLabel(it) }.eachCount()
            .entries.sortedByDescending { it.value }
    }

    val visibleCards = remember(
        ui.cards,
        ui.selectedCloudFilter,
        ui.selectedLangFilter,
        ui.selectedSiteFilter,
        ui.onlyWithSeeders,
    ) {
        ui.cards.filter { card ->
            val cloudOk = ui.selectedCloudFilter == "all" ||
                card.cloudTypes.any { it.equals(ui.selectedCloudFilter, ignoreCase = true) }
            val cardLang = card.lang.ifBlank { "zh" }.lowercase()
            val langOk = ui.selectedLangFilter == "all" || cardLang == ui.selectedLangFilter
            val siteOk = ui.selectedSiteFilter == "all" || cardSiteLabel(card).equals(ui.selectedSiteFilter, ignoreCase = true)
            val seedOk = !ui.onlyWithSeeders || card.seeders > 0
            cloudOk && langOk && siteOk && seedOk
        }
    }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .padding(horizontal = if (isWide) 22.dp else 14.dp, vertical = 10.dp),
    ) {
        // Header: MiaoSou Zine title + engine dot + Tri-state Adult Button
        Row(
            modifier = Modifier.fillMaxWidth(),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.SpaceBetween,
        ) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                Text(
                    text = "喵搜 MIAOSOU",
                    color = c.inkPrimary,
                    fontSize = if (isWide) 24.sp else 20.sp,
                    fontWeight = FontWeight.Black,
                    letterSpacing = (-0.5).sp,
                )
                val dotColor = when (engineStatus) {
                    EngineStatus.READY, EngineStatus.REMOTE -> c.emeraldOk
                    EngineStatus.STARTING -> c.accentPrimary
                    else -> c.adultRose
                }
                Row(
                    modifier = Modifier
                        .clip(RoundedCornerShape(999.dp))
                        .background(c.cardElevated)
                        .border(1.dp, c.stickerBorder.copy(alpha = 0.3f), RoundedCornerShape(999.dp))
                        .padding(horizontal = 8.dp, vertical = 3.dp),
                    verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.spacedBy(4.dp),
                ) {
                    Box(modifier = Modifier.size(7.dp).clip(CircleShape).background(dotColor))
                    Text(text = engineStatus.label, color = c.inkSecondary, fontSize = 10.5.sp, fontWeight = FontWeight.Bold)
                }
            }

            // Single-button tri-state adult toggle: default OFF, single tap MIXED, double tap ONLY
            TriStateAdultButton(
                mode = ui.adultMode,
                onModeChange = { vm.setAdultMode(it) },
            )
        }

        Spacer(Modifier.height(10.dp))

        // Sticker Search Bar
        StickerCard(
            modifier = Modifier.fillMaxWidth(),
            shadowOffset = 4.dp,
            cornerRadius = 14.dp,
        ) {
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(horizontal = 12.dp, vertical = 8.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Icon(Icons.Rounded.Search, contentDescription = null, tint = c.inkSecondary, modifier = Modifier.size(20.dp))
                Spacer(Modifier.width(8.dp))
                Box(modifier = Modifier.weight(1f)) {
                    if (ui.query.isEmpty()) {
                        Text(
                            text = when (ui.mode) {
                                SearchMode.ALL -> "全网联合秒搜（支持 -排除词、site:站名）…"
                                SearchMode.TELEGRAM -> "搜 368 个 TG 公开频道网盘、破解 APK 与原帖…"
                                SearchMode.TORRENTS -> "搜全网种子与破解/成人开放站（Rutor/Otomi/Coomer/JavDB…）"
                            },
                            color = c.inkMuted,
                            fontSize = 13.5.sp,
                            maxLines = 1,
                            overflow = TextOverflow.Ellipsis,
                        )
                    }
                    BasicTextField(
                        value = ui.query,
                        onValueChange = { vm.setQuery(it) },
                        singleLine = true,
                        textStyle = TextStyle(color = c.inkPrimary, fontSize = 14.5.sp, fontWeight = FontWeight.SemiBold),
                        cursorBrush = SolidColor(c.accentPrimary),
                        keyboardOptions = KeyboardOptions(imeAction = ImeAction.Search),
                        keyboardActions = KeyboardActions(
                            onSearch = {
                                keyboard?.hide()
                                vm.executeSearch()
                            },
                        ),
                        modifier = Modifier.fillMaxWidth(),
                    )
                }
                if (ui.query.isNotEmpty()) {
                    IconButton(onClick = { vm.setQuery("") }, modifier = Modifier.size(30.dp)) {
                        Icon(Icons.Rounded.Close, contentDescription = "清空", tint = c.inkMuted, modifier = Modifier.size(18.dp))
                    }
                }
                Spacer(Modifier.width(4.dp))
                Box(
                    modifier = Modifier
                        .clip(RoundedCornerShape(10.dp))
                        .background(if (ui.isSearching) c.adultRose else c.accentPrimary)
                        .border(1.5.dp, c.stickerBorder, RoundedCornerShape(10.dp))
                        .clickable {
                            keyboard?.hide()
                            if (ui.isSearching) vm.cancelSearch() else vm.executeSearch()
                        }
                        .padding(horizontal = 12.dp, vertical = 7.dp),
                ) {
                    if (ui.isSearching) {
                        Icon(Icons.Rounded.Stop, contentDescription = "停止", tint = Color.White, modifier = Modifier.size(18.dp))
                    } else {
                        Text(text = "开搜", color = c.onAccentPrimary, fontSize = 13.sp, fontWeight = FontWeight.Black)
                    }
                }
            }
        }

        Spacer(Modifier.height(8.dp))

        // Three Primary Channels (All | Telegram | Torrents) + Multi-language Pills + Force Refresh
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .horizontalScroll(rememberScrollState()),
            horizontalArrangement = Arrangement.spacedBy(8.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            SearchMode.entries.forEach { mode ->
                ZineFilterPill(
                    label = mode.label,
                    selected = ui.mode == mode,
                    onClick = { vm.setMode(mode) },
                )
            }
            Text("·", color = c.inkMuted, fontWeight = FontWeight.Black)
            SearchLanguage.entries.forEach { lang ->
                val enabled = appState.searchLanguages.contains(lang.code)
                ZineFilterPill(
                    label = "+${lang.label}",
                    selected = enabled,
                    onClick = { vm.toggleSearchLanguage(lang.code) },
                )
            }
            if (ui.currentPage >= 1 && !ui.isSearching) {
                ZineFilterPill(
                    label = "强制刷新",
                    selected = false,
                    onClick = { vm.resetCurrentKeyword(bypassCache = true) },
                )
            }
        }

        // Pre-search Category Routing Bar (unlocks 5 adult sub-categories when AdultMode != OFF)
        Spacer(Modifier.height(6.dp))
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .horizontalScroll(rememberScrollState()),
            horizontalArrangement = Arrangement.spacedBy(6.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            val cats = remember(ui.adultMode) {
                when (ui.adultMode) {
                    AdultMode.OFF -> SearchCategory.entries.filter { !it.isAdultOnly }
                    AdultMode.ONLY -> listOf(SearchCategory.ALL) + SearchCategory.entries.filter { it.isAdultOnly }
                    AdultMode.MIXED -> SearchCategory.entries
                }
            }
            cats.forEach { cat ->
                ZineFilterPill(
                    label = cat.label,
                    selected = ui.category == cat,
                    onClick = { vm.setCategory(cat) },
                )
            }
        }

        if (ui.translatedQueries.isNotEmpty()) {
            Spacer(Modifier.height(4.dp))
            Text(
                text = "多语种联动：" + ui.translatedQueries.entries.joinToString(" · ") { "${it.key.uppercase()}: ${it.value}" },
                color = c.inkSecondary,
                fontSize = 11.5.sp,
                fontWeight = FontWeight.Bold,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
        }

        // Sort Order + Seeders Toggle + Language Filter + Cloud Type Filter
        if (ui.cards.isNotEmpty()) {
            Spacer(Modifier.height(6.dp))
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .horizontalScroll(rememberScrollState()),
                horizontalArrangement = Arrangement.spacedBy(6.dp),
            ) {
                SortOrder.entries.forEach { order ->
                    ZineFilterPill(
                        label = order.label,
                        selected = ui.sortOrder == order,
                        onClick = { vm.setSortOrder(order) },
                    )
                }
                val hasSeeded = remember(ui.cards) { ui.cards.any { it.seeders > 0 } }
                if (hasSeeded) {
                    ZineFilterPill(
                        label = "仅有做种",
                        selected = ui.onlyWithSeeders,
                        onClick = { vm.toggleOnlyWithSeeders() },
                    )
                }
                val langCounts = remember(ui.cards) {
                    ui.cards.groupingBy { it.lang.ifBlank { "zh" }.lowercase() }.eachCount()
                }
                if (langCounts.size > 1) {
                    listOf("all" to "全语种", "zh" to "中文", "en" to "EN", "ja" to "JA", "ru" to "RU").forEach { (code, label) ->
                        val cnt = if (code == "all") ui.cards.size else (langCounts[code] ?: 0)
                        if (code == "all" || cnt > 0) {
                            ZineFilterPill(
                                label = label,
                                selected = ui.selectedLangFilter == code,
                                badge = cnt.toString(),
                                onClick = { vm.setLangFilter(if (ui.selectedLangFilter == code) "all" else code) },
                            )
                        }
                    }
                }
                cloudFilterOptions.forEach { (key, label) ->
                    val count = if (key == "all") ui.cards.size else ui.cards.count { it.cloudTypes.any { t -> t.equals(key, true) } }
                    if (key != "all" && count > 0) {
                        ZineFilterPill(
                            label = label,
                            selected = ui.selectedCloudFilter == key,
                            badge = count.toString(),
                            onClick = {
                                vm.setCloudFilter(if (ui.selectedCloudFilter == key) "all" else key)
                            },
                        )
                    }
                }
            }
        }

        // Source Telemetry & Quick Site Filter Strip (Tap any site pill to filter by that exact source!)
        if (siteCounts.size > 1) {
            Spacer(Modifier.height(5.dp))
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .horizontalScroll(rememberScrollState()),
                horizontalArrangement = Arrangement.spacedBy(5.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Text("来源：", color = c.inkMuted, fontSize = 11.sp, fontWeight = FontWeight.Bold)
                if (ui.selectedSiteFilter != "all") {
                    ZineFilterPill(
                        label = "全部站点",
                        selected = false,
                        badge = ui.cards.size.toString(),
                        onClick = { vm.setSiteFilter("all") },
                    )
                }
                siteCounts.take(14).forEach { (site, cnt) ->
                    ZineFilterPill(
                        label = site,
                        selected = ui.selectedSiteFilter.equals(site, ignoreCase = true),
                        badge = cnt.toString(),
                        onClick = { vm.setSiteFilter(site) },
                    )
                }
            }
        }

        // Soft SSE Streaming Progress & Telemetry Summary Bar
        AnimatedVisibility(visible = ui.isSearching || ui.doneInfo != null || ui.errorMessage != null) {
            Column(modifier = Modifier.fillMaxWidth().padding(top = 6.dp)) {
                if (ui.isSearching) {
                    val p = ui.progress
                    val ratio = if (p != null && p.total > 0) (p.done.toFloat() / p.total.toFloat()).coerceIn(0.05f, 1f) else 0.15f
                    LinearProgressIndicator(
                        progress = { ratio },
                        modifier = Modifier
                            .fillMaxWidth()
                            .height(5.dp)
                            .clip(RoundedCornerShape(999.dp)),
                        color = c.accentPrimary,
                        trackColor = c.cardElevated,
                    )
                    Spacer(Modifier.height(3.dp))
                    Text(
                        text = "极速聚合中 (${p?.done ?: 0}/${p?.total ?: 1}) · 已折叠 ${ui.cards.size} 张结果卡 · ${p?.stage ?: ""}",
                        color = c.inkMuted,
                        fontSize = 11.sp,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis,
                    )
                } else if (ui.errorMessage != null) {
                    Text(
                        text = "提示：${ui.errorMessage}",
                        color = c.adultRose,
                        fontSize = 12.sp,
                        fontWeight = FontWeight.Bold,
                    )
                } else if (ui.doneInfo != null) {
                    val d = ui.doneInfo!!
                    val cachedHits = ui.sourceStats.count { it.cached && it.hits > 0 }
                    val cacheNote = if (cachedHits > 0) " · ${cachedHits}源缓存秒出" else ""
                    val filterNote = if (visibleCards.size != ui.cards.size) "（筛选显示 ${visibleCards.size} 张）" else ""
                    Text(
                        text = "第 ${ui.currentPage} 轮完成 · 共 ${ui.cards.size} 张不重复卡$filterNote · 跳过 ${ui.totalSkippedSeen} 重复 · 耗时 ${d.elapsedMs}ms$cacheNote",
                        color = c.inkMuted,
                        fontSize = 11.sp,
                        maxLines = 2,
                        overflow = TextOverflow.Ellipsis,
                    )
                }
            }
        }

        Spacer(Modifier.height(8.dp))

        // Main Results Grid / Empty History View
        if (visibleCards.isEmpty() && !ui.isSearching) {
            Column(
                modifier = Modifier
                    .fillMaxSize()
                    .verticalScroll(rememberScrollState())
                    .padding(top = 8.dp, bottom = 24.dp),
                verticalArrangement = Arrangement.spacedBy(12.dp),
            ) {
                if (ui.cards.isNotEmpty()) {
                    StickerCard(modifier = Modifier.fillMaxWidth()) {
                        Column(modifier = Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                            Text("当前筛选条件下暂无匹配卡片", color = c.inkPrimary, fontWeight = FontWeight.Black)
                            Text("共有 ${ui.cards.size} 张结果卡被站点/网盘/做种筛选隐藏。", color = c.inkSecondary, fontSize = 12.5.sp)
                            ZineFilterPill(
                                label = "重置当前筛选",
                                selected = true,
                                onClick = {
                                    vm.setCloudFilter("all")
                                    vm.setLangFilter("all")
                                    vm.setSiteFilter("all")
                                    if (ui.onlyWithSeeders) vm.toggleOnlyWithSeeders()
                                },
                            )
                        }
                    }
                } else if (appState.searchHistory.isNotEmpty()) {
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.SpaceBetween,
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        Text("最近搜索", color = c.inkSecondary, fontSize = 13.sp, fontWeight = FontWeight.ExtraBold)
                        Text(
                            text = "清空",
                            color = c.inkMuted,
                            fontSize = 12.sp,
                            modifier = Modifier.clickable { vm.store.clearSearchHistory() },
                        )
                    }
                    FlowRow(
                        horizontalArrangement = Arrangement.spacedBy(8.dp),
                        verticalArrangement = Arrangement.spacedBy(8.dp),
                    ) {
                        appState.searchHistory.forEach { kw ->
                            ZineFilterPill(label = kw, selected = false, onClick = { vm.executeSearch(kw) })
                        }
                    }
                } else {
                    StickerCard(
                        modifier = Modifier.fillMaxWidth(),
                        showTape = true,
                    ) {
                        Column(modifier = Modifier.padding(18.dp), verticalArrangement = Arrangement.spacedBy(7.dp)) {
                            Text("欢迎使用 喵搜 MiaoSou v2.0", color = c.inkPrimary, fontSize = 17.sp, fontWeight = FontWeight.Black)
                            Text(
                                text = "• 「全网联合」一键并发通搜 368 个精洗 TG 活源 + 20+ 破解/游戏/成人开放站\n• 首屏 0ms 秒推原文、后台微批异步热补中文译文；同 InfoHash / 同网盘智能折叠\n• 高级语法：用「-排除词」（如 photoshop -教程）过滤噪音，或「site:站名」定点搜\n• 右上角「成人」按钮：默认关闭，单击混合，双击解锁 5 大成人细分超级源矩阵\n• 长按卡片可一键拉黑频道或指定收藏夹分类归档",
                                color = c.inkSecondary,
                                fontSize = 12.5.sp,
                                lineHeight = 19.5.sp,
                            )
                        }
                    }
                }
            }
        } else {
            LazyVerticalGrid(
                columns = GridCells.Fixed(if (isWide) 2 else 1),
                contentPadding = PaddingValues(bottom = 24.dp),
                verticalArrangement = Arrangement.spacedBy(12.dp),
                horizontalArrangement = Arrangement.spacedBy(12.dp),
                modifier = Modifier.fillMaxSize(),
            ) {
                items(visibleCards, key = { it.id }) { card ->
                    FoldedResultStickerCard(
                        card = card,
                        isBookmarked = bookmarkedIds.contains(card.id),
                        blurAdultImages = appState.blurAdultImages,
                        onBookmark = {
                            if (bookmarkedIds.contains(card.id)) {
                                vm.store.toggleBookmark(card)
                                vm.showToast("已取消收藏")
                            } else {
                                folderPickCard = card
                            }
                        },
                        onOpenDetail = { detailCard = card },
                        onOpenImage = { url -> lightboxImageUrl = url },
                        onSubscribeChannel = { ch ->
                            vm.subscribeDiscoveredChannel(ch, isAdult = card.isAdult)
                        },
                        onLongClick = { longPressedCard = card },
                        onCopy = { text, tip ->
                            copyToClipboard(context, text)
                            vm.showToast(tip)
                        },
                        onOpenUrl = { url -> openExternalUrl(context, url, vm) },
                        onPushRpc = { url -> vm.pushLinkToRpc(url, card.titleZh.ifBlank { card.title }) },
                    )
                }

                // Deep-digging footer card (spans full grid width)
                if (visibleCards.isNotEmpty()) {
                    item(span = { GridItemSpan(maxLineSpan) }) {
                        StickerCard(
                            modifier = Modifier.fillMaxWidth().padding(top = 4.dp),
                            onClick = { if (!ui.isSearching) vm.digMore() },
                            containerColor = if (ui.hasMore) c.accentPrimary else c.cardElevated,
                            shadowOffset = 3.dp,
                        ) {
                            Row(
                                modifier = Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 12.dp),
                                horizontalArrangement = Arrangement.Center,
                                verticalAlignment = Alignment.CenterVertically,
                            ) {
                                Icon(
                                    imageVector = if (ui.isSearching) Icons.Rounded.Refresh else Icons.Rounded.Explore,
                                    contentDescription = null,
                                    tint = if (ui.hasMore) c.onAccentPrimary else c.inkSecondary,
                                    modifier = Modifier.size(18.dp),
                                )
                                Spacer(Modifier.width(8.dp))
                                Text(
                                    text = when {
                                        ui.isSearching -> "正在深挖第 ${ui.currentPage + 1} 轮历史与扩展源…"
                                        ui.hasMore -> "继续深挖第 ${ui.currentPage + 1} 轮（沿历史游标翻页 + 唤醒更多源，跳过已看）"
                                        else -> "已挖到当前源库历史底部 · 点顶部「强制刷新」可重新抓取"
                                    },
                                    color = if (ui.hasMore) c.onAccentPrimary else c.inkSecondary,
                                    fontSize = 12.5.sp,
                                    fontWeight = FontWeight.Black,
                                )
                            }
                        }
                    }
                }
            }
        }
    }

    // Card Detail ModalBottomSheet (NOW fully scrollable + HD image lightbox + copy all links!)
    val sheetCard = detailCard
    if (sheetCard != null) {
        ModalBottomSheet(
            onDismissRequest = { detailCard = null },
            sheetState = rememberModalBottomSheetState(skipPartiallyExpanded = true),
            containerColor = c.cardBg,
        ) {
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .verticalScroll(rememberScrollState())
                    .padding(horizontal = 18.dp, vertical = 8.dp),
                verticalArrangement = Arrangement.spacedBy(10.dp),
            ) {
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.SpaceBetween,
                    verticalAlignment = Alignment.Top,
                ) {
                    Text(
                        text = sheetCard.titleZh.ifBlank { sheetCard.title },
                        color = c.inkPrimary,
                        fontSize = 17.sp,
                        fontWeight = FontWeight.Black,
                        modifier = Modifier.weight(1f),
                    )
                    IconButton(
                        onClick = { folderPickCard = sheetCard },
                        modifier = Modifier.size(32.dp),
                    ) {
                        Icon(
                            imageVector = if (bookmarkedIds.contains(sheetCard.id)) Icons.Rounded.Bookmark else Icons.Rounded.BookmarkBorder,
                            contentDescription = "收藏到文件夹",
                            tint = if (bookmarkedIds.contains(sheetCard.id)) c.accentPrimary else c.inkMuted,
                        )
                    }
                }
                if (sheetCard.titleZh.isNotBlank() && !sheetCard.title.equals(sheetCard.titleZh, ignoreCase = true)) {
                    Text(text = sheetCard.title, color = c.inkMuted, fontSize = 12.sp)
                }
                if (sheetCard.badges.isNotEmpty() || sheetCard.sourceSite.isNotBlank() || sheetCard.size.isNotBlank()) {
                    FlowRow(horizontalArrangement = Arrangement.spacedBy(6.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                        if (sheetCard.sourceSite.isNotBlank()) {
                            BadgeChip(text = sheetCard.sourceSite, bg = c.accentPrimary, fg = c.onAccentPrimary)
                        }
                        if (sheetCard.size.isNotBlank()) {
                            BadgeChip(text = sheetCard.size, bg = c.cardElevated, fg = c.inkPrimary)
                        }
                        if (sheetCard.seeders > 0) {
                            BadgeChip(
                                text = if (sheetCard.sourceSite == "GitHub") "★ ${sheetCard.seeders}" else "▲ ${sheetCard.seeders} 做种",
                                bg = c.emeraldOk.copy(alpha = 0.2f),
                                fg = c.emeraldOk,
                            )
                        }
                        sheetCard.badges.forEach { b ->
                            BadgeChip(text = b, bg = c.accentSecondary.copy(alpha = 0.25f), fg = c.inkPrimary)
                        }
                    }
                }
                if (sheetCard.images.isNotEmpty()) {
                    Row(
                        modifier = Modifier
                            .fillMaxWidth()
                            .horizontalScroll(rememberScrollState()),
                        horizontalArrangement = Arrangement.spacedBy(8.dp),
                    ) {
                        sheetCard.images.forEach { imgUrl ->
                            AsyncImage(
                                model = imgUrl,
                                contentDescription = null,
                                contentScale = ContentScale.Crop,
                                modifier = Modifier
                                    .size(width = 210.dp, height = 148.dp)
                                    .clip(RoundedCornerShape(10.dp))
                                    .border(1.5.dp, c.stickerBorder, RoundedCornerShape(10.dp))
                                    .clickable { lightboxImageUrl = imgUrl },
                            )
                        }
                    }
                }
                val bodyText = sheetCard.snippetZh.ifBlank { sheetCard.snippet }
                if (bodyText.isNotBlank()) {
                    Text(text = bodyText, color = c.inkSecondary, fontSize = 13.sp, lineHeight = 19.sp)
                }
                if (sheetCard.links.size > 1) {
                    Row(
                        modifier = Modifier.fillMaxWidth(),
                        horizontalArrangement = Arrangement.SpaceBetween,
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        Text("全部资源链接 (${sheetCard.links.size})", color = c.inkPrimary, fontSize = 13.sp, fontWeight = FontWeight.ExtraBold)
                        ZineFilterPill(
                            label = "一键复制全部",
                            selected = true,
                            onClick = {
                                val allText = sheetCard.links.joinToString("\n") { lk ->
                                    if (lk.password.isNotBlank()) "${lk.url} 提取码：${lk.password}" else lk.url
                                }
                                copyToClipboard(context, allText)
                                vm.showToast("已复制全部 ${sheetCard.links.size} 条链接")
                            },
                        )
                    }
                }
                sheetCard.links.take(14).forEach { lk ->
                    LinkActionRow(
                        link = lk,
                        onCopy = { txt, tip ->
                            copyToClipboard(context, txt)
                            vm.showToast(tip)
                        },
                        onOpenUrl = { url -> openExternalUrl(context, url, vm) },
                        onPushRpc = { url -> vm.pushLinkToRpc(url, sheetCard.titleZh.ifBlank { sheetCard.title }) },
                    )
                }
                if (sheetCard.postUrl.isNotBlank()) {
                    Row(
                        modifier = Modifier
                            .fillMaxWidth()
                            .clip(RoundedCornerShape(10.dp))
                            .background(c.cardElevated)
                            .clickable { openExternalUrl(context, sheetCard.postUrl, vm) }
                            .padding(horizontal = 12.dp, vertical = 10.dp),
                        verticalAlignment = Alignment.CenterVertically,
                        horizontalArrangement = Arrangement.SpaceBetween,
                    ) {
                        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                            Icon(Icons.Rounded.Send, contentDescription = null, tint = c.accentCyan, modifier = Modifier.size(16.dp))
                            Text(postLinkLabel(sheetCard), color = c.inkPrimary, fontSize = 13.sp, fontWeight = FontWeight.Bold)
                        }
                        Icon(Icons.Rounded.OpenInNew, contentDescription = null, tint = c.inkMuted, modifier = Modifier.size(16.dp))
                    }
                }
                Spacer(Modifier.height(24.dp))
            }
        }
    }

    // Bookmark Folder Picker Dialog
    val pickTarget = folderPickCard
    if (pickTarget != null) {
        AlertDialog(
            onDismissRequest = { folderPickCard = null },
            containerColor = c.cardBg,
            titleContentColor = c.inkPrimary,
            textContentColor = c.inkSecondary,
            title = { Text("收藏到哪个文件夹？", fontWeight = FontWeight.Black) },
            text = {
                Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text(
                        text = pickTarget.titleZh.ifBlank { pickTarget.title },
                        maxLines = 2,
                        overflow = TextOverflow.Ellipsis,
                        fontSize = 12.5.sp,
                        fontWeight = FontWeight.SemiBold,
                    )
                    appState.bookmarkFolders.forEach { folder ->
                        Row(
                            modifier = Modifier
                                .fillMaxWidth()
                                .clip(RoundedCornerShape(10.dp))
                                .background(c.cardElevated)
                                .clickable {
                                    vm.saveBookmarkToFolder(pickTarget, folder)
                                    folderPickCard = null
                                }
                                .padding(horizontal = 12.dp, vertical = 10.dp),
                            verticalAlignment = Alignment.CenterVertically,
                            horizontalArrangement = Arrangement.spacedBy(8.dp),
                        ) {
                            Icon(Icons.Rounded.Folder, contentDescription = null, tint = c.accentPrimary, modifier = Modifier.size(18.dp))
                            Text(folder, color = c.inkPrimary, fontWeight = FontWeight.Bold, fontSize = 13.5.sp)
                        }
                    }
                }
            },
            confirmButton = {
                TextButton(onClick = { folderPickCard = null }) {
                    Text("取消", color = c.inkMuted, fontWeight = FontWeight.Bold)
                }
            },
        )
    }

    // Fullscreen HD Cover Lightbox Dialog
    val previewImg = lightboxImageUrl
    if (previewImg != null) {
        Dialog(
            onDismissRequest = { lightboxImageUrl = null },
            properties = DialogProperties(usePlatformDefaultWidth = false),
        ) {
            Box(
                modifier = Modifier
                    .fillMaxSize()
                    .background(Color.Black.copy(alpha = 0.92f))
                    .clickable { lightboxImageUrl = null },
                contentAlignment = Alignment.Center,
            ) {
                AsyncImage(
                    model = previewImg,
                    contentDescription = null,
                    contentScale = ContentScale.Fit,
                    modifier = Modifier
                        .fillMaxWidth()
                        .padding(16.dp),
                )
                IconButton(
                    onClick = { lightboxImageUrl = null },
                    modifier = Modifier
                        .align(Alignment.TopEnd)
                        .padding(18.dp)
                        .clip(CircleShape)
                        .background(Color.Black.copy(alpha = 0.6f)),
                ) {
                    Icon(Icons.Rounded.Close, contentDescription = "关闭预览", tint = Color.White)
                }
            }
        }
    }

    // Long-press quick purification & bookmark menu
    val targetCard = longPressedCard
    if (targetCard != null) {
        AlertDialog(
            onDismissRequest = { longPressedCard = null },
            containerColor = c.cardBg,
            titleContentColor = c.inkPrimary,
            textContentColor = c.inkSecondary,
            title = { Text("快捷操作", fontWeight = FontWeight.Black) },
            text = {
                Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                    Text(targetCard.titleZh.ifBlank { targetCard.title }, maxLines = 2, overflow = TextOverflow.Ellipsis, fontWeight = FontWeight.Bold)
                    Row(
                        modifier = Modifier
                            .fillMaxWidth()
                            .clip(RoundedCornerShape(10.dp))
                            .background(c.accentPrimary.copy(alpha = 0.16f))
                            .clickable {
                                folderPickCard = targetCard
                                longPressedCard = null
                            }
                            .padding(12.dp),
                        verticalAlignment = Alignment.CenterVertically,
                        horizontalArrangement = Arrangement.spacedBy(8.dp),
                    ) {
                        Icon(Icons.Rounded.Folder, contentDescription = null, tint = c.accentPrimary)
                        Text("收藏并选择归档文件夹", color = c.inkPrimary, fontWeight = FontWeight.Bold)
                    }
                    if (targetCard.primaryChannel.isNotBlank()) {
                        Row(
                            modifier = Modifier
                                .fillMaxWidth()
                                .clip(RoundedCornerShape(10.dp))
                                .background(c.adultRose.copy(alpha = 0.14f))
                                .clickable {
                                    vm.blockChannelAndPurge(targetCard.primaryChannel)
                                    longPressedCard = null
                                }
                                .padding(12.dp),
                            verticalAlignment = Alignment.CenterVertically,
                            horizontalArrangement = Arrangement.spacedBy(8.dp),
                        ) {
                            Icon(Icons.Rounded.Block, contentDescription = null, tint = c.adultRose)
                            Text("一键拉黑来源 @${targetCard.primaryChannel}", color = c.adultRose, fontWeight = FontWeight.Bold)
                        }
                    }
                    Row(
                        modifier = Modifier
                            .fillMaxWidth()
                            .clip(RoundedCornerShape(10.dp))
                            .background(c.cardElevated)
                            .clickable {
                                copyToClipboard(context, targetCard.title)
                                vm.showToast("已复制原始标题")
                                longPressedCard = null
                            }
                            .padding(12.dp),
                        verticalAlignment = Alignment.CenterVertically,
                        horizontalArrangement = Arrangement.spacedBy(8.dp),
                    ) {
                        Icon(Icons.Rounded.ContentCopy, contentDescription = null, tint = c.inkPrimary)
                        Text("复制原始标题", color = c.inkPrimary, fontWeight = FontWeight.Bold)
                    }
                }
            },
            confirmButton = {
                TextButton(onClick = { longPressedCard = null }) {
                    Text("关闭", color = c.accentPrimary, fontWeight = FontWeight.Bold)
                }
            },
        )
    }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun FoldedResultStickerCard(
    card: FoldedCard,
    isBookmarked: Boolean,
    blurAdultImages: Boolean,
    onBookmark: () -> Unit,
    onOpenDetail: () -> Unit,
    onOpenImage: (String) -> Unit,
    onSubscribeChannel: (String) -> Unit,
    onLongClick: () -> Unit,
    onCopy: (String, String) -> Unit,
    onOpenUrl: (String) -> Unit,
    onPushRpc: (String) -> Unit,
) {
    val c = MiaoTheme.colors
    var expanded by remember(card.id) { mutableStateOf(card.links.size <= 1) }
    val hasTranslation = card.titleZh.isNotBlank()
    var showOriginal by remember(card.id) { mutableStateOf(false) }
    var imageUnblurred by remember(card.id) { mutableStateOf(false) }
    val displayTitle = if (hasTranslation && !showOriginal) card.titleZh else card.title
    val displaySnippet = if (hasTranslation && !showOriginal && card.snippetZh.isNotBlank()) card.snippetZh else card.snippet

    StickerCard(
        modifier = Modifier.fillMaxWidth(),
        onClick = { expanded = !expanded },
        onLongClick = onLongClick,
        borderColor = if (card.isAdult) c.adultRose else c.stickerBorder,
    ) {
        Column(modifier = Modifier.fillMaxWidth().padding(14.dp)) {
            // Top badges row
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Row(
                    horizontalArrangement = Arrangement.spacedBy(6.dp),
                    verticalAlignment = Alignment.CenterVertically,
                    modifier = Modifier.weight(1f),
                ) {
                    if (card.sourceCount > 1) {
                        BadgeChip(
                            text = "${card.sourceCount} 源折叠",
                            bg = c.accentPrimary,
                            fg = c.onAccentPrimary,
                        )
                    }
                    if (card.isAdult) {
                        BadgeChip(text = "18+", bg = c.adultRose, fg = Color.White)
                    }
                    if (card.lang.isNotBlank() && !card.lang.equals("zh", ignoreCase = true)) {
                        BadgeChip(text = card.lang.uppercase(), bg = c.cardElevated, fg = c.inkPrimary)
                    }
                    if (hasTranslation) {
                        val trLabel = when {
                            showOriginal -> "看译文"
                            card.translatedBy == "ai" -> "AI精翻·原文"
                            else -> "译文·原文"
                        }
                        Box(
                            modifier = Modifier
                                .clip(RoundedCornerShape(6.dp))
                                .background(if (showOriginal) c.cardElevated else c.accentSecondary.copy(alpha = 0.22f))
                                .border(1.dp, c.stickerBorder.copy(alpha = 0.35f), RoundedCornerShape(6.dp))
                                .clickable { showOriginal = !showOriginal }
                                .padding(horizontal = 6.dp, vertical = 2.dp),
                        ) {
                            Text(
                                text = trLabel,
                                color = if (showOriginal) c.inkSecondary else c.inkPrimary,
                                fontSize = 10.sp,
                                fontWeight = FontWeight.ExtraBold,
                            )
                        }
                    }
                    if (card.sourceSite.isNotBlank() && card.sourceSite != "TG") {
                        BadgeChip(text = card.sourceSite, bg = c.accentPrimary.copy(alpha = 0.22f), fg = c.inkPrimary)
                    } else if (card.primaryChannel.isNotBlank()) {
                        Text(
                            text = "@${card.primaryChannel}",
                            color = c.inkMuted,
                            fontSize = 11.sp,
                            fontWeight = FontWeight.Bold,
                            maxLines = 1,
                            overflow = TextOverflow.Ellipsis,
                        )
                    }
                }
                Row(verticalAlignment = Alignment.CenterVertically) {
                    IconButton(onClick = onOpenDetail, modifier = Modifier.size(28.dp)) {
                        Icon(Icons.Rounded.Info, contentDescription = "详情", tint = c.inkMuted, modifier = Modifier.size(18.dp))
                    }
                    IconButton(onClick = onBookmark, modifier = Modifier.size(28.dp)) {
                        Icon(
                            imageVector = if (isBookmarked) Icons.Rounded.Bookmark else Icons.Rounded.BookmarkBorder,
                            contentDescription = "收藏",
                            tint = if (isBookmarked) c.accentPrimary else c.inkMuted,
                            modifier = Modifier.size(19.dp),
                        )
                    }
                    Icon(
                        imageVector = if (expanded) Icons.Rounded.ExpandLess else Icons.Rounded.ExpandMore,
                        contentDescription = null,
                        tint = c.inkMuted,
                        modifier = Modifier.size(20.dp),
                    )
                }
            }

            Spacer(Modifier.height(6.dp))

            // Title (with inline bilingual original subtitle when translated)
            Text(
                text = displayTitle,
                color = c.inkPrimary,
                fontSize = 15.sp,
                fontWeight = FontWeight.ExtraBold,
                maxLines = if (expanded) 4 else 2,
                overflow = TextOverflow.Ellipsis,
            )
            if (hasTranslation && !showOriginal && !card.title.equals(card.titleZh, ignoreCase = true)) {
                Spacer(Modifier.height(2.dp))
                Text(
                    text = card.title,
                    color = c.inkMuted,
                    fontSize = 11.5.sp,
                    maxLines = if (expanded) 2 else 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }

            // Resource Health Metadata Strip (Seeders / Size / Date)
            if (card.seeders > 0 || card.size.isNotBlank() || card.datetime.length >= 10) {
                Spacer(Modifier.height(5.dp))
                Row(
                    horizontalArrangement = Arrangement.spacedBy(8.dp),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    if (card.seeders > 0) {
                        val seedLabel = if (card.sourceSite == "GitHub") "★ ${card.seeders}" else "▲ ${card.seeders} 做种"
                        BadgeChip(text = seedLabel, bg = c.emeraldOk.copy(alpha = 0.20f), fg = c.emeraldOk)
                    }
                    if (card.size.isNotBlank()) {
                        BadgeChip(text = card.size, bg = c.cardElevated, fg = c.inkPrimary)
                    }
                    if (card.datetime.length >= 10 && !card.datetime.startsWith("0001")) {
                        Text(
                            text = card.datetime.substring(0, 10),
                            color = c.inkMuted,
                            fontSize = 11.sp,
                            fontWeight = FontWeight.SemiBold,
                        )
                    }
                }
            }

            // Smart extracted platform / version / DLsite RJ / JAV-code sticker badges
            if (card.badges.isNotEmpty()) {
                Spacer(Modifier.height(5.dp))
                FlowRow(horizontalArrangement = Arrangement.spacedBy(5.dp), verticalArrangement = Arrangement.spacedBy(5.dp)) {
                    card.badges.forEach { badge ->
                        BadgeChip(
                            text = badge,
                            bg = if (card.isAdult) c.adultRose.copy(alpha = 0.22f) else c.accentSecondary.copy(alpha = 0.22f),
                            fg = c.inkPrimary,
                        )
                    }
                }
            }

            // Cover / Thumbnail preview with 18+ anti-embarrassment Gaussian blur mask + HD lightbox
            if (card.images.isNotEmpty()) {
                Spacer(Modifier.height(7.dp))
                val shouldBlur = card.isAdult && blurAdultImages && !imageUnblurred
                Box(
                    modifier = Modifier
                        .fillMaxWidth()
                        .height(132.dp)
                        .clip(RoundedCornerShape(10.dp))
                        .border(1.dp, c.stickerBorder.copy(alpha = 0.35f), RoundedCornerShape(10.dp))
                        .clickable {
                            if (shouldBlur) imageUnblurred = true else onOpenImage(card.images.first())
                        },
                    contentAlignment = Alignment.Center,
                ) {
                    AsyncImage(
                        model = card.images.first(),
                        contentDescription = null,
                        contentScale = ContentScale.Crop,
                        modifier = Modifier
                            .fillMaxSize()
                            .then(if (shouldBlur) Modifier.blur(18.dp) else Modifier),
                    )
                    if (shouldBlur) {
                        Row(
                            modifier = Modifier
                                .clip(RoundedCornerShape(999.dp))
                                .background(Color.Black.copy(alpha = 0.65f))
                                .padding(horizontal = 12.dp, vertical = 5.dp),
                            verticalAlignment = Alignment.CenterVertically,
                            horizontalArrangement = Arrangement.spacedBy(5.dp),
                        ) {
                            Icon(Icons.Rounded.Visibility, contentDescription = null, tint = Color.White, modifier = Modifier.size(14.dp))
                            Text("18+ 防社死模糊 · 点击预览", color = Color.White, fontSize = 11.sp, fontWeight = FontWeight.Bold)
                        }
                    }
                }
            }

            // Snippet
            if (displaySnippet.isNotBlank()) {
                Spacer(Modifier.height(4.dp))
                Text(
                    text = displaySnippet,
                    color = c.inkSecondary,
                    fontSize = 12.5.sp,
                    lineHeight = 18.sp,
                    maxLines = if (expanded) 8 else 2,
                    overflow = TextOverflow.Ellipsis,
                )
            }

            // Cloud type badges
            if (card.cloudTypes.isNotEmpty()) {
                Spacer(Modifier.height(8.dp))
                FlowRow(horizontalArrangement = Arrangement.spacedBy(5.dp), verticalArrangement = Arrangement.spacedBy(5.dp)) {
                    card.cloudTypes.forEach { t ->
                        BadgeChip(
                            text = cloudTypeDisplayName(t),
                            bg = c.cardElevated,
                            fg = c.inkPrimary,
                        )
                    }
                }
            }

            // Discover mode: 1-tap "+ Subscribe channel"
            if (card.discoveredChannel.isNotBlank()) {
                Spacer(Modifier.height(8.dp))
                Row(
                    modifier = Modifier
                        .clip(RoundedCornerShape(8.dp))
                        .background(c.accentPrimary)
                        .border(1.2.dp, c.stickerBorder, RoundedCornerShape(8.dp))
                        .clickable { onSubscribeChannel(card.discoveredChannel) }
                        .padding(horizontal = 10.dp, vertical = 5.dp),
                    verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.spacedBy(4.dp),
                ) {
                    Icon(Icons.Rounded.AddCircleOutline, contentDescription = null, tint = c.onAccentPrimary, modifier = Modifier.size(15.dp))
                    Text(
                        text = "+ 收录 @${card.discoveredChannel} 为我的频道源",
                        color = c.onAccentPrimary,
                        fontSize = 11.5.sp,
                        fontWeight = FontWeight.Black,
                    )
                }
            }

            // Expanded links & dynamic source jump action
            AnimatedVisibility(
                visible = expanded,
                enter = expandVertically() + fadeIn(),
                exit = shrinkVertically() + fadeOut(),
            ) {
                Column(modifier = Modifier.fillMaxWidth().padding(top = 10.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                    card.links.take(8).forEach { lk ->
                        LinkActionRow(link = lk, onCopy = onCopy, onOpenUrl = onOpenUrl, onPushRpc = onPushRpc)
                    }
                    if (card.postUrl.isNotBlank()) {
                        Row(
                            modifier = Modifier
                                .fillMaxWidth()
                                .clip(RoundedCornerShape(8.dp))
                                .background(c.cardElevated)
                                .clickable { onOpenUrl(card.postUrl) }
                                .padding(horizontal = 10.dp, vertical = 7.dp),
                            verticalAlignment = Alignment.CenterVertically,
                            horizontalArrangement = Arrangement.SpaceBetween,
                        ) {
                            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                                Icon(Icons.Rounded.Send, contentDescription = null, tint = c.accentCyan, modifier = Modifier.size(15.dp))
                                Text(postLinkLabel(card), color = c.inkPrimary, fontSize = 12.sp, fontWeight = FontWeight.Bold)
                            }
                            Icon(Icons.Rounded.OpenInNew, contentDescription = null, tint = c.inkMuted, modifier = Modifier.size(15.dp))
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun LinkActionRow(
    link: ResourceLink,
    onCopy: (String, String) -> Unit,
    onOpenUrl: (String) -> Unit,
    onPushRpc: (String) -> Unit,
) {
    val c = MiaoTheme.colors
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(9.dp))
            .background(c.cardElevated)
            .border(1.dp, c.stickerBorder.copy(alpha = 0.25f), RoundedCornerShape(9.dp))
            .padding(horizontal = 10.dp, vertical = 7.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.SpaceBetween,
    ) {
        Column(modifier = Modifier.weight(1f)) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                Text(
                    text = cloudTypeDisplayName(link.type),
                    color = c.accentPrimary,
                    fontSize = 11.5.sp,
                    fontWeight = FontWeight.Black,
                )
                if (link.password.isNotBlank()) {
                    Text(
                        text = "提取码: ${link.password}",
                        color = c.emeraldOk,
                        fontSize = 11.sp,
                        fontWeight = FontWeight.Bold,
                    )
                }
            }
            Text(
                text = link.url,
                color = c.inkSecondary,
                fontSize = 11.sp,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
        }
        Row(horizontalArrangement = Arrangement.spacedBy(4.dp)) {
            IconButton(
                onClick = {
                    val text = if (link.password.isNotBlank()) "${link.url} 提取码：${link.password}" else link.url
                    onCopy(text, "已复制链接${if (link.password.isNotBlank()) "与提取码" else ""}")
                },
                modifier = Modifier.size(30.dp),
            ) {
                Icon(Icons.Rounded.ContentCopy, contentDescription = "复制", tint = c.inkPrimary, modifier = Modifier.size(16.dp))
            }
            IconButton(
                onClick = { onOpenUrl(link.url) },
                modifier = Modifier.size(30.dp),
            ) {
                Icon(Icons.Rounded.OpenInNew, contentDescription = "唤起本地App", tint = c.accentCyan, modifier = Modifier.size(16.dp))
            }
            if (link.type.equals("magnet", ignoreCase = true) || link.url.startsWith("magnet:") || link.url.endsWith(".torrent")) {
                IconButton(
                    onClick = { onPushRpc(link.url) },
                    modifier = Modifier.size(30.dp),
                ) {
                    Icon(Icons.Rounded.CloudUpload, contentDescription = "推送离线下载", tint = c.emeraldOk, modifier = Modifier.size(16.dp))
                }
            }
        }
    }
}

@Composable
private fun BadgeChip(text: String, bg: Color, fg: Color) {
    Box(
        modifier = Modifier
            .clip(RoundedCornerShape(6.dp))
            .background(bg)
            .padding(horizontal = 7.dp, vertical = 2.dp),
    ) {
        Text(text = text, color = fg, fontSize = 10.5.sp, fontWeight = FontWeight.Black)
    }
}

private fun cardSiteLabel(card: FoldedCard): String {
    val s = card.sourceSite.trim()
    if (s.isNotEmpty() && !s.equals("TG", ignoreCase = true)) return s
    if (card.primaryChannel.isNotBlank()) return "TG"
    return "其他"
}

private fun postLinkLabel(card: FoldedCard): String {
    val u = card.postUrl.lowercase()
    return when {
        u.contains("t.me/") || u.contains("telegram.me/") -> "直达 Telegram 原帖"
        u.contains("github.com/") -> "直达 GitHub 仓库"
        card.sourceSite.isNotBlank() && !card.sourceSite.equals("TG", ignoreCase = true) -> "查看 ${card.sourceSite} 详情页"
        else -> "打开原帖详情页"
    }
}

fun cloudTypeDisplayName(type: String): String = when (type.lowercase()) {
    "quark" -> "夸克网盘"
    "aliyun" -> "阿里云盘"
    "baidu" -> "百度网盘"
    "115" -> "115网盘"
    "uc" -> "UC网盘"
    "123" -> "123云盘"
    "tianyi" -> "天翼云盘"
    "xunlei" -> "迅雷云盘"
    "mobile" -> "移动云盘"
    "pikpak" -> "PikPak"
    "gofile" -> "Gofile"
    "pixeldrain" -> "Pixeldrain"
    "mega" -> "MEGA"
    "mediafire" -> "MediaFire"
    "buzzheavier" -> "Buzzheavier"
    "qiwi" -> "Qiwi"
    "1fichier" -> "1Fichier"
    "workupload" -> "Workupload"
    "magnet" -> "磁力链接"
    "ed2k" -> "电驴"
    "github" -> "GitHub"
    "apk" -> "APK直链"
    "telegram" -> "Telegram"
    else -> "直链"
}

private fun copyToClipboard(context: Context, text: String) {
    val cm = context.getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
    cm.setPrimaryClip(ClipData.newPlainText("MiaoSou", text))
}

private fun openExternalUrl(context: Context, rawUrl: String, vm: MiaoSouViewModel) {
    runCatching {
        val intent = Intent(Intent.ACTION_VIEW, Uri.parse(rawUrl)).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
        context.startActivity(intent)
    }.onFailure {
        copyToClipboard(context, rawUrl)
        vm.showToast("未找到可直接打开的应用，已为你复制链接")
    }
}
