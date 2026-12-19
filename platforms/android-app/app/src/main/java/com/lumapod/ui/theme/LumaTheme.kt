// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.ui.theme

import android.os.Build
import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.focusable
import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Typography
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.dynamicDarkColorScheme
import androidx.compose.material3.dynamicLightColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.compositionLocalOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.composed
import androidx.compose.ui.draw.scale
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Shape
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.lumapod.model.ThemeMode

val LocalIsTvMode = compositionLocalOf { false }

private val LumaDarkColorScheme = darkColorScheme(
    primary = Color(0xFFD0BAFF),
    onPrimary = Color(0xFF331868),
    primaryContainer = Color(0xFF4B3082),
    onPrimaryContainer = Color(0xFFEADDFF),
    secondary = Color(0xFFE9A8D8),
    onSecondary = Color(0xFF491A3F),
    secondaryContainer = Color(0xFF633057),
    onSecondaryContainer = Color(0xFFFFD8F1),
    tertiary = Color(0xFF78EBCC),
    onTertiary = Color(0xFF00382C),
    tertiaryContainer = Color(0xFF005141),
    onTertiaryContainer = Color(0xFF9AF7DD),
    background = Color(0xFF0E0C14),
    onBackground = Color(0xFFF6F2FF),
    surface = Color(0xFF0E0C14),
    onSurface = Color(0xFFF6F2FF),
    surfaceVariant = Color(0xFF272335),
    onSurfaceVariant = Color(0xFFC8C2D6),
    surfaceContainerLowest = Color(0xFF09070F),
    surfaceContainerLow = Color(0xFF16131E),
    surfaceContainer = Color(0xFF1C1927),
    surfaceContainerHigh = Color(0xFF252133),
    surfaceContainerHighest = Color(0xFF302B41),
    outline = Color(0xFF564F69),
    outlineVariant = Color(0xFF3A344B),
    error = Color(0xFFFFB4AB),
    onError = Color(0xFF690005),
    errorContainer = Color(0xFF93000A),
    onErrorContainer = Color(0xFFFFDAD6)
)

private val LumaLightColorScheme = lightColorScheme(
    primary = Color(0xFF6443B5),
    onPrimary = Color(0xFFFFFFFF),
    primaryContainer = Color(0xFFE9DDFF),
    onPrimaryContainer = Color(0xFF21005D),
    secondary = Color(0xFF8C467B),
    onSecondary = Color(0xFFFFFFFF),
    secondaryContainer = Color(0xFFFFD8F1),
    onSecondaryContainer = Color(0xFF38042E),
    tertiary = Color(0xFF006B58),
    onTertiary = Color(0xFFFFFFFF),
    tertiaryContainer = Color(0xFF9BF6DB),
    onTertiaryContainer = Color(0xFF002019),
    background = Color(0xFFFBF8FF),
    onBackground = Color(0xFF1B1924),
    surface = Color(0xFFFBF8FF),
    onSurface = Color(0xFF1B1924),
    surfaceVariant = Color(0xFFE8E1F3),
    onSurfaceVariant = Color(0xFF4A4458),
    surfaceContainerLowest = Color(0xFFFFFFFF),
    surfaceContainerLow = Color(0xFFF5F0FC),
    surfaceContainer = Color(0xFFEFE9F8),
    surfaceContainerHigh = Color(0xFFE8E1F3),
    surfaceContainerHighest = Color(0xFFE0D8EC),
    outline = Color(0xFF7B748A),
    outlineVariant = Color(0xFFCCC4D9),
    error = Color(0xFFBA1A1A),
    onError = Color(0xFFFFFFFF),
    errorContainer = Color(0xFFFFDAD6),
    onErrorContainer = Color(0xFF410002)
)

private val LumaTypography = Typography(
    headlineSmall = TextStyle(
        fontWeight = FontWeight.SemiBold,
        fontSize = 24.sp,
        lineHeight = 32.sp
    ),
    titleLarge = TextStyle(
        fontWeight = FontWeight.SemiBold,
        fontSize = 20.sp,
        lineHeight = 28.sp
    ),
    titleMedium = TextStyle(
        fontWeight = FontWeight.SemiBold,
        fontSize = 16.sp,
        lineHeight = 24.sp
    ),
    bodyLarge = TextStyle(
        fontWeight = FontWeight.Normal,
        fontSize = 15.sp,
        lineHeight = 22.sp
    ),
    bodyMedium = TextStyle(
        fontWeight = FontWeight.Normal,
        fontSize = 13.5.sp,
        lineHeight = 20.sp
    ),
    labelLarge = TextStyle(
        fontWeight = FontWeight.Medium,
        fontSize = 14.sp,
        lineHeight = 20.sp
    )
)

@Composable
fun LumaPodTheme(
    themeMode: ThemeMode,
    dynamicColor: Boolean,
    isTv: Boolean,
    content: @Composable () -> Unit
) {
    val darkTheme = when (themeMode) {
        ThemeMode.DARK -> true
        ThemeMode.LIGHT -> false
        ThemeMode.SYSTEM -> if (isTv) true else isSystemInDarkTheme()
    }

    val context = LocalContext.current
    val colorScheme = when {
        dynamicColor && !isTv && Build.VERSION.SDK_INT >= Build.VERSION_CODES.S -> {
            if (darkTheme) dynamicDarkColorScheme(context) else dynamicLightColorScheme(context)
        }
        darkTheme -> LumaDarkColorScheme
        else -> LumaLightColorScheme
    }

    CompositionLocalProvider(LocalIsTvMode provides isTv) {
        MaterialTheme(
            colorScheme = colorScheme,
            typography = LumaTypography,
            content = content
        )
    }
}

/**
 * Adds crisp Material 3 D-pad / keyboard focus ring and subtle scale animation
 * for Android TV remotes and keyboard navigation while remaining clean on touch.
 */
fun Modifier.tvFocusRing(
    shape: Shape = RoundedCornerShape(16.dp),
    borderWidth: Dp = 2.5.dp,
    scaleOnFocus: Float = 1.02f,
    focusedTintAlpha: Float = 0f,
    onFocusChange: ((Boolean) -> Unit)? = null
): Modifier = composed {
    var focused by remember { mutableStateOf(false) }
    val scale by animateFloatAsState(
        targetValue = if (focused && scaleOnFocus != 1f) scaleOnFocus else 1f,
        animationSpec = tween(durationMillis = 120),
        label = "tvFocusScale"
    )
    val ringColor by animateColorAsState(
        targetValue = if (focused) MaterialTheme.colorScheme.primary else Color.Transparent,
        animationSpec = tween(durationMillis = 120),
        label = "tvFocusBorder"
    )
    val fillTint by animateColorAsState(
        targetValue = if (focused && focusedTintAlpha > 0f) {
            MaterialTheme.colorScheme.primary.copy(alpha = focusedTintAlpha)
        } else {
            Color.Transparent
        },
        animationSpec = tween(durationMillis = 120),
        label = "tvFocusFill"
    )
    this
        .then(if (scaleOnFocus != 1f) Modifier.scale(scale) else Modifier)
        .then(if (focusedTintAlpha > 0f) Modifier.background(fillTint, shape) else Modifier)
        .border(BorderStroke(borderWidth, ringColor), shape)
        .onFocusChanged {
            focused = it.isFocused
            onFocusChange?.invoke(it.isFocused)
        }
}

fun Modifier.tvFocusableContainer(
    shape: Shape = RoundedCornerShape(16.dp),
    scaleOnFocus: Float = 1.02f
): Modifier = this
    .tvFocusRing(shape = shape, scaleOnFocus = scaleOnFocus)
    .focusable()
