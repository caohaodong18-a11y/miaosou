package io.miaosou.app.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Bookmark
import androidx.compose.material.icons.rounded.Hub
import androidx.compose.material.icons.rounded.Search
import androidx.compose.material.icons.rounded.Tune
import androidx.compose.material3.Icon
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import io.miaosou.app.ui.screens.BookmarksScreen
import io.miaosou.app.ui.screens.SearchScreen
import io.miaosou.app.ui.screens.SettingsScreen
import io.miaosou.app.ui.screens.SourcesScreen
import io.miaosou.app.ui.theme.MiaoSouTheme
import io.miaosou.app.ui.theme.MiaoTheme
import io.miaosou.app.ui.theme.ZineCanvasBackground

private enum class MiaoTab(val label: String, val icon: ImageVector) {
    SEARCH("搜资源", Icons.Rounded.Search),
    SOURCES("频道源", Icons.Rounded.Hub),
    BOOKMARKS("收藏夹", Icons.Rounded.Bookmark),
    SETTINGS("设置", Icons.Rounded.Tune),
}

@Composable
fun MiaoSouApp(vm: MiaoSouViewModel) {
    val appState by vm.appState.collectAsState()
    val toastMsg by vm.toastMessage.collectAsState()
    var activeTab by remember { mutableStateOf(MiaoTab.SEARCH) }
    val snackbarHostState = remember { SnackbarHostState() }

    LaunchedEffect(toastMsg) {
        val msg = toastMsg
        if (!msg.isNullOrBlank()) {
            snackbarHostState.showSnackbar(msg)
            vm.consumeToast()
        }
    }

    MiaoSouTheme(
        themeMode = appState.themeMode,
        accentPreset = appState.accentPreset,
    ) {
        val c = MiaoTheme.colors
        ZineCanvasBackground {
            BoxWithConstraints(modifier = Modifier.fillMaxSize()) {
                val isTabletWide = maxWidth >= 720.dp

                Scaffold(
                    containerColor = Color.Transparent,
                    contentWindowInsets = WindowInsets(0, 0, 0, 0),
                    snackbarHost = { SnackbarHost(snackbarHostState) },
                    bottomBar = {
                        if (!isTabletWide) {
                            ZineBottomBar(activeTab = activeTab, onSelect = { activeTab = it })
                        }
                    },
                ) { innerPadding ->
                    Row(
                        modifier = Modifier
                            .fillMaxSize()
                            .padding(innerPadding)
                            .statusBarsPadding(),
                    ) {
                        if (isTabletWide) {
                            ZineSideRail(activeTab = activeTab, onSelect = { activeTab = it })
                        }
                        Box(
                            modifier = Modifier
                                .weight(1f)
                                .fillMaxHeight(),
                        ) {
                            when (activeTab) {
                                MiaoTab.SEARCH -> SearchScreen(vm = vm, isWide = isTabletWide)
                                MiaoTab.SOURCES -> SourcesScreen(vm = vm, isWide = isTabletWide)
                                MiaoTab.BOOKMARKS -> BookmarksScreen(vm = vm, isWide = isTabletWide)
                                MiaoTab.SETTINGS -> SettingsScreen(vm = vm, isWide = isTabletWide)
                            }
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun ZineSideRail(activeTab: MiaoTab, onSelect: (MiaoTab) -> Unit) {
    val c = MiaoTheme.colors
    Column(
        modifier = Modifier
            .width(86.dp)
            .fillMaxHeight()
            .background(c.navBg.copy(alpha = 0.92f))
            .border(width = 1.5.dp, color = c.stickerBorder.copy(alpha = 0.25f))
            .navigationBarsPadding()
            .padding(vertical = 18.dp, horizontal = 10.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Box(
            modifier = Modifier
                .clip(RoundedCornerShape(12.dp))
                .background(c.accentPrimary)
                .border(1.8.dp, c.stickerBorder, RoundedCornerShape(12.dp))
                .padding(horizontal = 10.dp, vertical = 6.dp),
        ) {
            Text(
                text = "喵搜",
                color = c.onAccentPrimary,
                fontSize = 15.sp,
                fontWeight = FontWeight.Black,
            )
        }
        Spacer(Modifier.height(8.dp))
        MiaoTab.entries.forEach { tab ->
            val selected = tab == activeTab
            val shape = RoundedCornerShape(12.dp)
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .clip(shape)
                    .background(if (selected) c.accentPrimary else Color.Transparent)
                    .then(
                        if (selected) Modifier.border(1.5.dp, c.stickerBorder, shape) else Modifier,
                    )
                    .clickable { onSelect(tab) }
                    .padding(vertical = 10.dp),
                horizontalAlignment = Alignment.CenterHorizontally,
            ) {
                Icon(
                    imageVector = tab.icon,
                    contentDescription = tab.label,
                    tint = if (selected) c.onAccentPrimary else c.inkSecondary,
                    modifier = Modifier.size(22.dp),
                )
                Spacer(Modifier.height(3.dp))
                Text(
                    text = tab.label,
                    color = if (selected) c.onAccentPrimary else c.inkSecondary,
                    fontSize = 11.sp,
                    fontWeight = if (selected) FontWeight.ExtraBold else FontWeight.SemiBold,
                )
            }
        }
    }
}

@Composable
private fun ZineBottomBar(activeTab: MiaoTab, onSelect: (MiaoTab) -> Unit) {
    val c = MiaoTheme.colors
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .background(c.navBg.copy(alpha = 0.96f))
            .border(width = 1.5.dp, color = c.stickerBorder.copy(alpha = 0.25f))
            .navigationBarsPadding()
            .padding(horizontal = 12.dp, vertical = 8.dp),
        horizontalArrangement = Arrangement.SpaceAround,
        verticalAlignment = Alignment.CenterVertically,
    ) {
        MiaoTab.entries.forEach { tab ->
            val selected = tab == activeTab
            val shape = RoundedCornerShape(12.dp)
            Row(
                modifier = Modifier
                    .clip(shape)
                    .background(if (selected) c.accentPrimary else Color.Transparent)
                    .then(if (selected) Modifier.border(1.5.dp, c.stickerBorder, shape) else Modifier)
                    .clickable { onSelect(tab) }
                    .padding(horizontal = 12.dp, vertical = 8.dp),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(5.dp),
            ) {
                Icon(
                    imageVector = tab.icon,
                    contentDescription = tab.label,
                    tint = if (selected) c.onAccentPrimary else c.inkSecondary,
                    modifier = Modifier.size(19.dp),
                )
                if (selected) {
                    Text(
                        text = tab.label,
                        color = c.onAccentPrimary,
                        fontSize = 12.sp,
                        fontWeight = FontWeight.ExtraBold,
                    )
                }
            }
        }
    }
}
