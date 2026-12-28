package io.miaosou.app.ui.theme

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Typography
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.Immutable
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.luminance
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.sp
import io.miaosou.app.data.AccentPalettePreset
import io.miaosou.app.data.ThemeMode

@Immutable
data class MiaoZineColors(
    val isDark: Boolean,
    val paperBg: Color,
    val dotGrid: Color,
    val cardBg: Color,
    val cardElevated: Color,
    val inkPrimary: Color,
    val inkSecondary: Color,
    val inkMuted: Color,
    val stickerBorder: Color,
    val hardShadow: Color,
    val accentPrimary: Color,
    val onAccentPrimary: Color,
    val accentSecondary: Color,
    val onAccentSecondary: Color,
    val accentCyan: Color,
    val adultRose: Color,
    val emeraldOk: Color,
    val tapeTint: Color,
    val navBg: Color,
)

private fun bestOnColor(bg: Color): Color =
    if (bg.luminance() > 0.42f) Color(0xFF0D0E12) else Color(0xFFFFFFFF)

fun buildMiaoZineColors(isDark: Boolean, preset: AccentPalettePreset): MiaoZineColors {
    val primary = Color(if (isDark) preset.darkPrimaryArgb else preset.lightPrimaryArgb)
    val secondary = Color(if (isDark) preset.darkSecondaryArgb else preset.lightSecondaryArgb)

    return if (isDark) {
        MiaoZineColors(
            isDark = true,
            paperBg = Color(0xFF0D0E12),
            dotGrid = Color(0x18FFFFFF),
            cardBg = Color(0xFF161821),
            cardElevated = Color(0xFF1F2230),
            inkPrimary = Color(0xFFF7F7FA),
            inkSecondary = Color(0xFFB4BACE),
            inkMuted = Color(0xFF777E96),
            stickerBorder = Color(0xFFEAEAF2),
            hardShadow = Color(0xFF000000),
            accentPrimary = primary,
            onAccentPrimary = bestOnColor(primary),
            accentSecondary = secondary,
            onAccentSecondary = bestOnColor(secondary),
            accentCyan = Color(0xFF00F0FF),
            adultRose = Color(0xFFFF2E88),
            emeraldOk = Color(0xFF34D399),
            tapeTint = primary.copy(alpha = 0.72f),
            navBg = Color(0xFF12141C),
        )
    } else {
        MiaoZineColors(
            isDark = false,
            paperBg = Color(0xFFF3EFE6), // Warm Japanese zine paper inherited from Nekoview
            dotGrid = Color(0x1A141418),
            cardBg = Color(0xFFFFFFFF),
            cardElevated = Color(0xFFFAF7F0),
            inkPrimary = Color(0xFF141418),
            inkSecondary = Color(0xFF474A57),
            inkMuted = Color(0xFF7B7F8F),
            stickerBorder = Color(0xFF141418),
            hardShadow = Color(0xFF141418),
            accentPrimary = primary,
            onAccentPrimary = bestOnColor(primary),
            accentSecondary = secondary,
            onAccentSecondary = bestOnColor(secondary),
            accentCyan = Color(0xFF0088CC),
            adultRose = Color(0xFFE11D48),
            emeraldOk = Color(0xFF059669),
            tapeTint = Color(0xFFE8FF3B).copy(alpha = 0.82f),
            navBg = Color(0xFFECE6D8),
        )
    }
}

val LocalMiaoZineColors = staticCompositionLocalOf {
    buildMiaoZineColors(isDark = true, preset = AccentPalettePreset.ZINE_ACID)
}

object MiaoTheme {
    val colors: MiaoZineColors
        @Composable get() = LocalMiaoZineColors.current
}

private fun buildTypography(c: MiaoZineColors): Typography = Typography(
    displaySmall = TextStyle(
        fontSize = 28.sp,
        lineHeight = 32.sp,
        fontWeight = FontWeight.Black,
        letterSpacing = (-0.8).sp,
        color = c.inkPrimary,
    ),
    headlineSmall = TextStyle(
        fontSize = 21.sp,
        lineHeight = 25.sp,
        fontWeight = FontWeight.ExtraBold,
        letterSpacing = (-0.4).sp,
        color = c.inkPrimary,
    ),
    titleMedium = TextStyle(
        fontSize = 15.sp,
        lineHeight = 20.sp,
        fontWeight = FontWeight.Bold,
        color = c.inkPrimary,
    ),
    bodyMedium = TextStyle(
        fontSize = 13.5.sp,
        lineHeight = 19.sp,
        fontWeight = FontWeight.Normal,
        color = c.inkSecondary,
    ),
    labelMedium = TextStyle(
        fontSize = 12.sp,
        lineHeight = 16.sp,
        fontWeight = FontWeight.Bold,
        letterSpacing = 0.3.sp,
        color = c.inkSecondary,
    ),
    labelSmall = TextStyle(
        fontSize = 11.sp,
        lineHeight = 14.sp,
        fontWeight = FontWeight.Bold,
        letterSpacing = 0.2.sp,
        color = c.inkMuted,
    ),
)

@Composable
fun MiaoSouTheme(
    themeMode: ThemeMode = ThemeMode.AUTO,
    accentPreset: AccentPalettePreset = AccentPalettePreset.ZINE_ACID,
    content: @Composable () -> Unit,
) {
    val systemDark = isSystemInDarkTheme()
    val isDark = when (themeMode) {
        ThemeMode.AUTO -> systemDark
        ThemeMode.DARK -> true
        ThemeMode.LIGHT -> false
    }
    val zine = buildMiaoZineColors(isDark = isDark, preset = accentPreset)
    val scheme = if (isDark) {
        darkColorScheme(
            primary = zine.accentPrimary,
            onPrimary = zine.onAccentPrimary,
            secondary = zine.accentSecondary,
            onSecondary = zine.onAccentSecondary,
            tertiary = zine.accentCyan,
            background = zine.paperBg,
            onBackground = zine.inkPrimary,
            surface = zine.cardBg,
            onSurface = zine.inkPrimary,
            surfaceVariant = zine.cardElevated,
            onSurfaceVariant = zine.inkSecondary,
            outline = zine.stickerBorder,
        )
    } else {
        lightColorScheme(
            primary = zine.accentPrimary,
            onPrimary = zine.onAccentPrimary,
            secondary = zine.accentSecondary,
            onSecondary = zine.onAccentSecondary,
            tertiary = zine.accentCyan,
            background = zine.paperBg,
            onBackground = zine.inkPrimary,
            surface = zine.cardBg,
            onSurface = zine.inkPrimary,
            surfaceVariant = zine.cardElevated,
            onSurfaceVariant = zine.inkSecondary,
            outline = zine.stickerBorder,
        )
    }

    CompositionLocalProvider(LocalMiaoZineColors provides zine) {
        MaterialTheme(
            colorScheme = scheme,
            typography = buildTypography(zine),
            content = content,
        )
    }
}
