package io.miaosou.app.ui.theme

import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.animateDpAsState
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.spring
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.combinedClickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.interaction.collectIsPressedAsState
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.LocalFireDepartment
import androidx.compose.material.icons.rounded.Shield
import androidx.compose.material.icons.rounded.Visibility
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableLongStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.rotate
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import io.miaosou.app.data.AdultMode
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

/**
 * Zine / Scrapbook halftone dot paper canvas inherited from Nekoview.
 */
@Composable
fun ZineCanvasBackground(
    modifier: Modifier = Modifier,
    content: @Composable BoxScope.() -> Unit,
) {
    val c = MiaoTheme.colors
    Box(
        modifier = modifier
            .fillMaxSize()
            .background(c.paperBg),
    ) {
        Canvas(modifier = Modifier.fillMaxSize()) {
            val w = size.width
            val h = size.height
            drawRect(
                brush = Brush.radialGradient(
                    colors = listOf(c.accentPrimary.copy(alpha = if (c.isDark) 0.08f else 0.11f), Color.Transparent),
                    center = Offset(w * 0.08f, h * 0.05f),
                    radius = maxOf(w, h) * 0.45f,
                ),
            )
            drawRect(
                brush = Brush.radialGradient(
                    colors = listOf(c.accentSecondary.copy(alpha = if (c.isDark) 0.09f else 0.08f), Color.Transparent),
                    center = Offset(w * 0.92f, h * 0.88f),
                    radius = maxOf(w, h) * 0.45f,
                ),
            )
            val step = 22.dp.toPx()
            val dotRadius = 1.15.dp.toPx()
            var y = step / 2f
            while (y < h) {
                var x = step / 2f
                while (x < w) {
                    drawCircle(color = c.dotGrid, radius = dotRadius, center = Offset(x, y))
                    x += step
                }
                y += step
            }
        }
        content()
    }
}

/**
 * Die-cut Neo-Brutalist Sticker Card with hard offset shadow, crisp border, spring press,
 * haptic feedback, optional washi tape, and optional long-press support.
 */
@OptIn(ExperimentalFoundationApi::class)
@Composable
fun StickerCard(
    modifier: Modifier = Modifier,
    onClick: (() -> Unit)? = null,
    onLongClick: (() -> Unit)? = null,
    containerColor: Color = MiaoTheme.colors.cardBg,
    borderColor: Color = MiaoTheme.colors.stickerBorder,
    shadowColor: Color = MiaoTheme.colors.hardShadow,
    cornerRadius: Dp = 14.dp,
    borderWidth: Dp = 1.8.dp,
    shadowOffset: Dp = 4.dp,
    showTape: Boolean = false,
    tapeColor: Color = MiaoTheme.colors.tapeTint,
    content: @Composable BoxScope.() -> Unit,
) {
    val haptic = LocalHapticFeedback.current
    val interactionSource = remember { MutableInteractionSource() }
    val isPressed by interactionSource.collectIsPressedAsState()
    val interactive = onClick != null || onLongClick != null

    val pressShift by animateDpAsState(
        targetValue = if (isPressed && interactive) shadowOffset * 0.72f else 0.dp,
        animationSpec = spring(dampingRatio = Spring.DampingRatioMediumBouncy, stiffness = Spring.StiffnessMediumLow),
        label = "stickerPressShift",
    )
    val scale by animateFloatAsState(
        targetValue = if (isPressed && interactive) 0.985f else 1f,
        animationSpec = spring(dampingRatio = Spring.DampingRatioMediumBouncy, stiffness = Spring.StiffnessMedium),
        label = "stickerScale",
    )
    val shape = RoundedCornerShape(cornerRadius)

    Box(
        modifier = modifier
            .graphicsLayer {
                scaleX = scale
                scaleY = scale
            }
            .padding(end = shadowOffset, bottom = shadowOffset),
    ) {
        Box(
            modifier = Modifier
                .matchParentSize()
                .offset(x = shadowOffset, y = shadowOffset)
                .clip(shape)
                .background(shadowColor),
        )
        Box(
            modifier = Modifier
                .offset(x = pressShift, y = pressShift)
                .clip(shape)
                .background(containerColor)
                .border(borderWidth, borderColor, shape)
                .then(
                    if (interactive) {
                        Modifier.combinedClickable(
                            interactionSource = interactionSource,
                            indication = null,
                            onClick = {
                                haptic.performHapticFeedback(HapticFeedbackType.TextHandleMove)
                                onClick?.invoke()
                            },
                            onLongClick = {
                                haptic.performHapticFeedback(HapticFeedbackType.LongPress)
                                onLongClick?.invoke()
                            },
                        )
                    } else Modifier,
                ),
            content = content,
        )
        if (showTape) {
            WashiTapeStrip(
                color = tapeColor,
                modifier = Modifier
                    .align(Alignment.TopCenter)
                    .offset(y = (-8).dp + pressShift)
                    .rotate(-2.2f),
            )
        }
    }
}

@Composable
fun WashiTapeStrip(
    color: Color = MiaoTheme.colors.tapeTint,
    modifier: Modifier = Modifier,
) {
    val borderColor = MiaoTheme.colors.stickerBorder.copy(alpha = 0.35f)
    Canvas(
        modifier = modifier
            .width(62.dp)
            .height(15.dp),
    ) {
        drawRect(color = color)
        val stripeStep = 8.dp.toPx()
        var x = -size.height
        while (x < size.width + size.height) {
            drawLine(
                color = Color.White.copy(alpha = 0.25f),
                start = Offset(x, size.height),
                end = Offset(x + size.height, 0f),
                strokeWidth = 2.dp.toPx(),
            )
            x += stripeStep
        }
        drawRect(color = borderColor, style = Stroke(width = 1.dp.toPx()))
    }
}

/**
 * Single-button tri-state adult content toggle:
 * - Default: OFF ("成人:关")
 * - Single tap: toggle OFF <-> MIXED ("成人:开")
 * - Double tap: enter ONLY ("仅成人")
 */
@Composable
fun TriStateAdultButton(
    mode: AdultMode,
    onModeChange: (AdultMode) -> Unit,
    modifier: Modifier = Modifier,
) {
    val c = MiaoTheme.colors
    val haptic = LocalHapticFeedback.current
    val scope = rememberCoroutineScope()
    var lastTapMs by remember { mutableLongStateOf(0L) }
    var pendingSingleTap by remember { remember { mutableStateOfJob() } }

    val bgColor by animateColorAsState(
        targetValue = when (mode) {
            AdultMode.OFF -> c.cardElevated
            AdultMode.MIXED -> c.accentPrimary
            AdultMode.ONLY -> c.adultRose
        },
        label = "adultBtnBg",
    )
    val fgColor by animateColorAsState(
        targetValue = when (mode) {
            AdultMode.OFF -> c.inkSecondary
            AdultMode.MIXED -> c.onAccentPrimary
            AdultMode.ONLY -> Color.White
        },
        label = "adultBtnFg",
    )

    val (icon, label) = when (mode) {
        AdultMode.OFF -> Icons.Rounded.Shield to "成人:关"
        AdultMode.MIXED -> Icons.Rounded.Visibility to "成人:开"
        AdultMode.ONLY -> Icons.Rounded.LocalFireDepartment to "仅成人"
    }

    val shape = RoundedCornerShape(10.dp)
    Box(
        modifier = modifier
            .clip(shape)
            .background(bgColor)
            .border(1.5.dp, if (mode == AdultMode.OFF) c.stickerBorder.copy(alpha = 0.45f) else c.stickerBorder, shape)
            .clickable {
                val now = System.currentTimeMillis()
                if (now - lastTapMs <= 300L) {
                    // Double tap -> ONLY adult mode
                    pendingSingleTap?.cancel()
                    pendingSingleTap = null
                    lastTapMs = 0L
                    haptic.performHapticFeedback(HapticFeedbackType.LongPress)
                    onModeChange(AdultMode.ONLY)
                } else {
                    lastTapMs = now
                    pendingSingleTap?.cancel()
                    pendingSingleTap = scope.launch {
                        delay(260L)
                        haptic.performHapticFeedback(HapticFeedbackType.TextHandleMove)
                        val next = when (mode) {
                            AdultMode.OFF -> AdultMode.MIXED
                            AdultMode.MIXED -> AdultMode.OFF
                            AdultMode.ONLY -> AdultMode.OFF
                        }
                        onModeChange(next)
                    }
                }
            }
            .padding(horizontal = 10.dp, vertical = 7.dp),
    ) {
        Row(
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(5.dp),
        ) {
            Icon(icon, contentDescription = label, tint = fgColor, modifier = Modifier.size(15.dp))
            Text(
                text = label,
                color = fgColor,
                fontSize = 12.sp,
                fontWeight = FontWeight.ExtraBold,
            )
        }
    }
}

private fun mutableStateOfJob() = androidx.compose.runtime.mutableStateOf<Job?>(null)

@Composable
fun ZineFilterPill(
    label: String,
    selected: Boolean,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    badge: String? = null,
) {
    val c = MiaoTheme.colors
    val bg by animateColorAsState(if (selected) c.accentPrimary else c.cardBg, label = "pillBg")
    val fg by animateColorAsState(if (selected) c.onAccentPrimary else c.inkPrimary, label = "pillFg")
    val shape = RoundedCornerShape(999.dp)

    Row(
        modifier = modifier
            .clip(shape)
            .background(bg)
            .border(1.4.dp, if (selected) c.stickerBorder else c.stickerBorder.copy(alpha = 0.4f), shape)
            .clickable(onClick = onClick)
            .padding(horizontal = 12.dp, vertical = 6.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Text(text = label, color = fg, fontSize = 12.sp, fontWeight = FontWeight.Bold)
        if (!badge.isNullOrBlank()) {
            Spacer(Modifier.width(5.dp))
            Text(
                text = badge,
                color = fg.copy(alpha = 0.78f),
                fontSize = 10.5.sp,
                fontWeight = FontWeight.Black,
            )
        }
    }
}
