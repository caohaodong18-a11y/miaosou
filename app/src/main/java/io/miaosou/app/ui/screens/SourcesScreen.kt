package io.miaosou.app.ui.screens

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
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
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.Close
import androidx.compose.material.icons.rounded.DeleteOutline
import androidx.compose.material3.Checkbox
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import io.miaosou.app.ui.MiaoSouViewModel
import io.miaosou.app.ui.theme.MiaoTheme
import io.miaosou.app.ui.theme.StickerCard
import io.miaosou.app.ui.theme.ZineFilterPill

@OptIn(ExperimentalLayoutApi::class)
@Composable
fun SourcesScreen(vm: MiaoSouViewModel, isWide: Boolean) {
    val c = MiaoTheme.colors
    val state by vm.appState.collectAsState()
    var subTab by remember { mutableIntStateOf(0) } // 0: 常规频道, 1: 成人/小众源, 2: 黑名单与屏蔽词

    var newChannelInput by remember { mutableStateOf("") }
    var newChannelTitle by remember { mutableStateOf("") }
    var newBlockedKw by remember { mutableStateOf("") }

    val regularChannels = remember(state.channels) { state.channels.filter { !it.isAdult } }
    val adultChannels = remember(state.channels) { state.channels.filter { it.isAdult } }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .padding(horizontal = if (isWide) 22.dp else 14.dp, vertical = 10.dp),
    ) {
        Text("频道源 & 净化中心", color = c.inkPrimary, fontSize = 22.sp, fontWeight = FontWeight.Black)
        Spacer(Modifier.height(8.dp))

        Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            ZineFilterPill("常规频道", subTab == 0, badge = regularChannels.size.toString(), onClick = { subTab = 0 })
            ZineFilterPill("成人/小众源", subTab == 1, badge = adultChannels.size.toString(), onClick = { subTab = 1 })
            ZineFilterPill(
                "黑名单/屏蔽词",
                subTab == 2,
                badge = (state.blockedChannels.size + state.blockedKeywords.size).toString(),
                onClick = { subTab = 2 },
            )
        }

        Spacer(Modifier.height(10.dp))

        if (subTab == 0 || subTab == 1) {
            val isAdultTab = subTab == 1
            StickerCard(modifier = Modifier.fillMaxWidth()) {
                Column(modifier = Modifier.padding(12.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text(
                        text = if (isAdultTab) "添加成人/小众公开频道（仅在开启成人开关时参与搜索）" else "添加常规公开频道（支持 @用户名 或 t.me 链接）",
                        color = c.inkSecondary,
                        fontSize = 12.sp,
                        fontWeight = FontWeight.Bold,
                    )
                    Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
                        OutlinedTextField(
                            value = newChannelInput,
                            onValueChange = { newChannelInput = it },
                            placeholder = { Text("@channel_name", fontSize = 13.sp) },
                            singleLine = true,
                            modifier = Modifier.weight(1f),
                        )
                        OutlinedTextField(
                            value = newChannelTitle,
                            onValueChange = { newChannelTitle = it },
                            placeholder = { Text("备注名(可选)", fontSize = 13.sp) },
                            singleLine = true,
                            modifier = Modifier.weight(0.8f),
                        )
                        IconButton(
                            onClick = {
                                if (vm.store.addChannelSource(newChannelInput, newChannelTitle, isAdult = isAdultTab)) {
                                    vm.showToast("已添加频道源")
                                    newChannelInput = ""
                                    newChannelTitle = ""
                                } else {
                                    vm.showToast("频道已存在或格式无效")
                                }
                            },
                            modifier = Modifier
                                .clip(RoundedCornerShape(10.dp))
                                .background(c.accentPrimary),
                        ) {
                            Icon(Icons.Rounded.Add, contentDescription = "添加", tint = c.onAccentPrimary)
                        }
                    }
                }
            }

            Spacer(Modifier.height(10.dp))

            val list = if (isAdultTab) adultChannels else regularChannels
            LazyColumn(
                verticalArrangement = Arrangement.spacedBy(8.dp),
                contentPadding = PaddingValues(bottom = 24.dp),
            ) {
                items(list, key = { it.username }) { ch ->
                    StickerCard(modifier = Modifier.fillMaxWidth(), shadowOffset = 3.dp) {
                        Row(
                            modifier = Modifier.fillMaxWidth().padding(horizontal = 12.dp, vertical = 10.dp),
                            verticalAlignment = Alignment.CenterVertically,
                            horizontalArrangement = Arrangement.SpaceBetween,
                        ) {
                            Column(modifier = Modifier.weight(1f)) {
                                Text(ch.title, color = c.inkPrimary, fontSize = 14.5.sp, fontWeight = FontWeight.Bold)
                                Text(
                                    text = "@${ch.username} · ${ch.description.ifBlank { ch.category }}",
                                    color = c.inkMuted,
                                    fontSize = 11.5.sp,
                                )
                            }
                            Row(verticalAlignment = Alignment.CenterVertically) {
                                Switch(checked = ch.enabled, onCheckedChange = { vm.store.toggleChannel(ch.username) })
                                IconButton(onClick = { vm.store.removeChannel(ch.username) }) {
                                    Icon(Icons.Rounded.DeleteOutline, contentDescription = "删除", tint = c.inkMuted, modifier = Modifier.size(19.dp))
                                }
                            }
                        }
                    }
                }
            }
        } else {
            LazyColumn(
                verticalArrangement = Arrangement.spacedBy(12.dp),
                contentPadding = PaddingValues(bottom = 24.dp),
            ) {
                item {
                    StickerCard(modifier = Modifier.fillMaxWidth()) {
                        Column(modifier = Modifier.padding(14.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                            Text("添加自定义屏蔽词 / 正则", color = c.inkPrimary, fontWeight = FontWeight.ExtraBold)
                            Text("支持普通词（如“求赞助”）或正则（如 /VIP\\d+/），内置已自动洗掉菠菜推广", color = c.inkMuted, fontSize = 11.5.sp)
                            Row(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalAlignment = Alignment.CenterVertically) {
                                OutlinedTextField(
                                    value = newBlockedKw,
                                    onValueChange = { newBlockedKw = it },
                                    placeholder = { Text("输入屏蔽词或 /正则/", fontSize = 13.sp) },
                                    singleLine = true,
                                    modifier = Modifier.weight(1f),
                                )
                                IconButton(
                                    onClick = {
                                        if (newBlockedKw.isNotBlank()) {
                                            vm.store.addBlockedKeyword(newBlockedKw)
                                            newBlockedKw = ""
                                            vm.showToast("已添加屏蔽规则")
                                        }
                                    },
                                    modifier = Modifier.clip(RoundedCornerShape(10.dp)).background(c.accentPrimary),
                                ) {
                                    Icon(Icons.Rounded.Add, contentDescription = "添加", tint = c.onAccentPrimary)
                                }
                            }
                            if (state.blockedKeywords.isNotEmpty()) {
                                FlowRow(horizontalArrangement = Arrangement.spacedBy(6.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                                    state.blockedKeywords.forEach { kw ->
                                        Row(
                                            modifier = Modifier
                                                .clip(RoundedCornerShape(999.dp))
                                                .background(c.cardElevated)
                                                .clickable { vm.store.removeBlockedKeyword(kw) }
                                                .padding(horizontal = 10.dp, vertical = 5.dp),
                                            verticalAlignment = Alignment.CenterVertically,
                                            horizontalArrangement = Arrangement.spacedBy(4.dp),
                                        ) {
                                            Text(kw, color = c.inkPrimary, fontSize = 12.sp)
                                            Icon(Icons.Rounded.Close, contentDescription = "移除", tint = c.inkMuted, modifier = Modifier.size(14.dp))
                                        }
                                    }
                                }
                            }
                        }
                    }
                }
                item {
                    StickerCard(modifier = Modifier.fillMaxWidth()) {
                        Column(modifier = Modifier.padding(14.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                            Text("已拉黑频道 (${state.blockedChannels.size})", color = c.inkPrimary, fontWeight = FontWeight.ExtraBold)
                            if (state.blockedChannels.isEmpty()) {
                                Text("暂无拉黑频道。在搜索页长按任意卡片即可一键拉黑垃圾频道。", color = c.inkMuted, fontSize = 12.sp)
                            } else {
                                FlowRow(horizontalArrangement = Arrangement.spacedBy(6.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                                    state.blockedChannels.forEach { ch ->
                                        Row(
                                            modifier = Modifier
                                                .clip(RoundedCornerShape(999.dp))
                                                .background(c.adultRose.copy(alpha = 0.16f))
                                                .clickable { vm.store.unblockChannel(ch) }
                                                .padding(horizontal = 10.dp, vertical = 5.dp),
                                            verticalAlignment = Alignment.CenterVertically,
                                            horizontalArrangement = Arrangement.spacedBy(4.dp),
                                        ) {
                                            Text("@$ch", color = c.adultRose, fontSize = 12.sp, fontWeight = FontWeight.Bold)
                                            Icon(Icons.Rounded.Close, contentDescription = "解除", tint = c.adultRose, modifier = Modifier.size(14.dp))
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
