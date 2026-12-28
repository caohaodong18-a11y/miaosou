package io.miaosou.app.ui.screens

import android.content.ClipData
import android.content.ClipboardManager
import android.content.Context
import android.content.Intent
import android.net.Uri
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.grid.GridCells
import androidx.compose.foundation.lazy.grid.LazyVerticalGrid
import androidx.compose.foundation.lazy.grid.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.ContentCopy
import androidx.compose.material.icons.rounded.DeleteOutline
import androidx.compose.material.icons.rounded.OpenInNew
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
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
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import io.miaosou.app.ui.MiaoSouViewModel
import io.miaosou.app.ui.theme.MiaoTheme
import io.miaosou.app.ui.theme.StickerCard
import io.miaosou.app.ui.theme.ZineFilterPill

@Composable
fun BookmarksScreen(vm: MiaoSouViewModel, isWide: Boolean) {
    val c = MiaoTheme.colors
    val context = LocalContext.current
    val state by vm.appState.collectAsState()
    var selectedFolder by remember { mutableStateOf("全部") }

    val visible = remember(state.bookmarks, selectedFolder) {
        if (selectedFolder == "全部") state.bookmarks
        else state.bookmarks.filter { it.folder == selectedFolder }
    }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .padding(horizontal = if (isWide) 22.dp else 14.dp, vertical = 10.dp),
    ) {
        Text("本地收藏夹", color = c.inkPrimary, fontSize = 22.sp, fontWeight = FontWeight.Black)
        Text("完整保存在本地，原频道失效也不丢记录；支持全量配置包同步", color = c.inkMuted, fontSize = 11.5.sp)
        Spacer(Modifier.height(10.dp))

        Row(
            modifier = Modifier.fillMaxWidth().horizontalScroll(rememberScrollState()),
            horizontalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            ZineFilterPill("全部", selectedFolder == "全部", badge = state.bookmarks.size.toString(), onClick = { selectedFolder = "全部" })
            state.bookmarkFolders.forEach { folder ->
                val cnt = state.bookmarks.count { it.folder == folder }
                ZineFilterPill(folder, selectedFolder == folder, badge = cnt.toString(), onClick = { selectedFolder = folder })
            }
        }

        Spacer(Modifier.height(10.dp))

        if (visible.isEmpty()) {
            StickerCard(modifier = Modifier.fillMaxWidth(), showTape = true) {
                Column(modifier = Modifier.padding(18.dp)) {
                    Text("这里还是空的", color = c.inkPrimary, fontWeight = FontWeight.ExtraBold)
                    Spacer(Modifier.height(4.dp))
                    Text("在搜索结果卡片右上角点击书签图标，即可把宝藏资源永久存到本地。", color = c.inkSecondary, fontSize = 13.sp)
                }
            }
        } else {
            LazyVerticalGrid(
                columns = GridCells.Fixed(if (isWide) 2 else 1),
                contentPadding = PaddingValues(bottom = 24.dp),
                verticalArrangement = Arrangement.spacedBy(10.dp),
                horizontalArrangement = Arrangement.spacedBy(10.dp),
            ) {
                items(visible, key = { it.id }) { bm ->
                    val card = bm.card
                    StickerCard(modifier = Modifier.fillMaxWidth()) {
                        Column(modifier = Modifier.padding(14.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                            Row(
                                modifier = Modifier.fillMaxWidth(),
                                horizontalArrangement = Arrangement.SpaceBetween,
                                verticalAlignment = Alignment.CenterVertically,
                            ) {
                                Text(
                                    text = "${bm.folder} · @${card.primaryChannel.ifBlank { "资源" }}",
                                    color = c.inkMuted,
                                    fontSize = 11.sp,
                                    fontWeight = FontWeight.Bold,
                                )
                                IconButton(
                                    onClick = {
                                        vm.store.toggleBookmark(card)
                                        vm.showToast("已移除收藏")
                                    },
                                    modifier = Modifier.size(26.dp),
                                ) {
                                    Icon(Icons.Rounded.DeleteOutline, contentDescription = "移除", tint = c.inkMuted, modifier = Modifier.size(18.dp))
                                }
                            }
                            Text(card.title, color = c.inkPrimary, fontSize = 15.sp, fontWeight = FontWeight.ExtraBold, maxLines = 2, overflow = TextOverflow.Ellipsis)
                            if (card.snippet.isNotBlank()) {
                                Text(card.snippet, color = c.inkSecondary, fontSize = 12.sp, maxLines = 2, overflow = TextOverflow.Ellipsis)
                            }
                            card.links.take(3).forEach { lk ->
                                Row(
                                    modifier = Modifier.fillMaxWidth(),
                                    horizontalArrangement = Arrangement.SpaceBetween,
                                    verticalAlignment = Alignment.CenterVertically,
                                ) {
                                    Text(
                                        text = "${cloudTypeDisplayName(lk.type)} ${if (lk.password.isNotBlank()) "[码:${lk.password}]" else ""}",
                                        color = c.accentPrimary,
                                        fontSize = 12.sp,
                                        fontWeight = FontWeight.Bold,
                                    )
                                    Row {
                                        IconButton(
                                            onClick = {
                                                val cm = context.getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
                                                val txt = if (lk.password.isNotBlank()) "${lk.url} 提取码：${lk.password}" else lk.url
                                                cm.setPrimaryClip(ClipData.newPlainText("MiaoSou", txt))
                                                vm.showToast("已复制链接")
                                            },
                                            modifier = Modifier.size(28.dp),
                                        ) {
                                            Icon(Icons.Rounded.ContentCopy, contentDescription = "复制", tint = c.inkPrimary, modifier = Modifier.size(16.dp))
                                        }
                                        IconButton(
                                            onClick = {
                                                runCatching {
                                                    context.startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(lk.url)).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
                                                }
                                            },
                                            modifier = Modifier.size(28.dp),
                                        ) {
                                            Icon(Icons.Rounded.OpenInNew, contentDescription = "打开", tint = c.accentCyan, modifier = Modifier.size(16.dp))
                                        }
                                    }
                                }
                            }
                        }
                    }
                }
            }
        }
    }
}
