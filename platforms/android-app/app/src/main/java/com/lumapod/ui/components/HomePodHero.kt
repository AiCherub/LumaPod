// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.ui.components

import android.graphics.BitmapFactory
import androidx.annotation.DrawableRes
import androidx.compose.animation.Crossfade
import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.graphics.drawscope.withTransform
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.IntSize
import androidx.compose.ui.unit.dp
import com.lumapod.R
import com.lumapod.i18n.LumaLocale
import com.lumapod.model.BackendMode
import com.lumapod.model.EngineSnapshot
import com.lumapod.model.LightMode
import com.lumapod.model.LumaUiState
import com.lumapod.model.parseHexColorInt
import kotlin.math.roundToInt

internal data class TopGlowSpec(
    val cx: Float,
    val cy: Float,
    val rx: Float,
    val aspectY: Float
)

enum class HomePodArtworkKind(
    @DrawableRes val drawableRes: Int,
    internal val vignetteStart: Float,
    internal val vignetteRadius: Float,
    internal val haloCenterY: Float,
    internal val glows: List<TopGlowSpec>
) {
    DUO(
        drawableRes = R.drawable.homepod_duo,
        vignetteStart = 0.82f,
        vignetteRadius = 0.54f,
        haloCenterY = 0.42f,
        glows = listOf(
            TopGlowSpec(cx = 0.3755f, cy = 0.212f, rx = 0.1415f, aspectY = 0.205f),
            TopGlowSpec(cx = 0.668f, cy = 0.510f, rx = 0.113f, aspectY = 0.372f)
        )
    ),
    FULL(
        drawableRes = R.drawable.homepod_full,
        vignetteStart = 0.78f,
        vignetteRadius = 0.52f,
        haloCenterY = 0.34f,
        glows = listOf(
            TopGlowSpec(cx = 0.500f, cy = 0.1835f, rx = 0.184f, aspectY = 0.264f)
        )
    ),
    MINI(
        drawableRes = R.drawable.homepod,
        vignetteStart = 0.74f,
        vignetteRadius = 0.50f,
        haloCenterY = 0.36f,
        glows = listOf(
            TopGlowSpec(cx = 618f / 1254f, cy = 282f / 1254f, rx = 260f / 1254f, aspectY = 0.38f)
        )
    );

    companion object {
        fun forState(connected: Boolean, model: String?, deviceName: String?, manual: Boolean = false): HomePodArtworkKind {
            if (!connected) return DUO
            val m = model.orEmpty()
            val n = deviceName.orEmpty()
            val isMini = m.contains("mini", ignoreCase = true) ||
                m.contains("AudioAccessory5", ignoreCase = true) ||
                m.contains("AudioAccessory11", ignoreCase = true) ||
                ((manual || LumaLocale.isManualModelPlaceholder(m)) && n.contains("mini", ignoreCase = true))
            return if (isMini) MINI else FULL
        }
    }
}

/**
 * Live HomePod Sound Glow preview that switches artwork based on the connected
 * HomePod model (defaulting to HomePod 2nd gen + HomePod mini duo when idle),
 * smoothly animating palette transitions and adapting cleanly to M3 surfaces.
 */
@Composable
fun HomePodArtwork(
    kind: HomePodArtworkKind,
    hexColors: List<String>,
    lit: Boolean,
    backdropColor: Color,
    modifier: Modifier = Modifier
) {
    val context = LocalContext.current
    val raw0 = Color(parseHexColorInt(hexColors.getOrElse(0) { "#9A75FF" }))
    val raw1 = Color(parseHexColorInt(hexColors.getOrElse(1) { "#E98BDD" }))
    val raw2 = Color(parseHexColorInt(hexColors.getOrElse(2) { "#6FBBFF" }))

    val c0 by animateColorAsState(targetValue = raw0, animationSpec = tween(420), label = "glow0")
    val c1 by animateColorAsState(targetValue = raw1, animationSpec = tween(420), label = "glow1")
    val c2 by animateColorAsState(targetValue = raw2, animationSpec = tween(420), label = "glow2")

    Crossfade(
        targetState = kind,
        animationSpec = tween(360),
        label = "homepod_artwork",
        modifier = modifier.aspectRatio(1f)
    ) { activeKind ->
        val speakerBitmap = remember(context, activeKind) {
            BitmapFactory.decodeResource(context.resources, activeKind.drawableRes)?.asImageBitmap()
        }

        Canvas(modifier = Modifier.fillMaxSize()) {
            val side = minOf(size.width, size.height)
            val dx = (size.width - side) / 2f
            val dy = (size.height - side) / 2f

            // Soft ambient halo behind HomePod(s)
            if (lit) {
                drawCircle(
                    brush = Brush.radialGradient(
                        colors = listOf(c0.copy(alpha = 0.28f), c1.copy(alpha = 0.14f), Color.Transparent),
                        center = Offset(size.width / 2f, size.height * activeKind.haloCenterY),
                        radius = side * 0.52f
                    ),
                    radius = side * 0.52f,
                    center = Offset(size.width / 2f, size.height * activeKind.haloCenterY)
                )
            }

            // Speaker artwork with smooth circular edge vignette into surface backdrop
            if (speakerBitmap != null) {
                drawImage(
                    image = speakerBitmap,
                    dstOffset = IntOffset(dx.roundToInt(), dy.roundToInt()),
                    dstSize = IntSize(side.roundToInt(), side.roundToInt())
                )
                drawRect(
                    brush = Brush.radialGradient(
                        colorStops = arrayOf(
                            0.0f to Color.Transparent,
                            activeKind.vignetteStart to Color.Transparent,
                            0.99f to backdropColor
                        ),
                        center = Offset(size.width / 2f, size.height / 2f),
                        radius = side * activeKind.vignetteRadius
                    )
                )
            }

            if (!lit) return@Canvas

            val glowColors = listOf(c0, c1, c2)
            activeKind.glows.forEach { glow ->
                val unit = (glow.rx * side) / 260f
                withTransform({
                    translate(left = dx + glow.cx * side, top = dy + glow.cy * side)
                    scale(scaleX = unit, scaleY = unit * glow.aspectY, pivot = Offset.Zero)
                }) {
                    for (i in 0..2) {
                        val center = Offset((i - 1) * 118f, 0f)
                        drawCircle(
                            brush = Brush.radialGradient(
                                colors = listOf(glowColors[i].copy(alpha = 0.42f), glowColors[i].copy(alpha = 0f)),
                                center = center,
                                radius = 380f
                            ),
                            radius = 500f,
                            center = Offset.Zero
                        )
                    }
                    drawCircle(
                        brush = Brush.linearGradient(
                            colors = glowColors,
                            start = Offset(-262f, 0f),
                            end = Offset(262f, 0f)
                        ),
                        radius = 260f,
                        center = Offset.Zero
                    )
                    drawCircle(
                        brush = Brush.radialGradient(
                            colorStops = arrayOf(
                                0.0f to Color(0xAAFFFFFF),
                                0.52f to Color(0x22FFFFFF),
                                0.80f to Color.Transparent,
                                1.0f to Color(0x99090714)
                            ),
                            center = Offset.Zero,
                            radius = 260f
                        ),
                        radius = 261f,
                        center = Offset.Zero
                    )
                }
            }
        }
    }
}

@Composable
fun ColorSwatchRow(
    hexColors: List<String>,
    dotSize: Dp = 14.dp,
    spacing: Dp = 6.dp,
    modifier: Modifier = Modifier
) {
    Row(
        modifier = modifier,
        horizontalArrangement = Arrangement.spacedBy(spacing),
        verticalAlignment = Alignment.CenterVertically
    ) {
        hexColors.take(3).forEach { hex ->
            Box(
                modifier = Modifier
                    .size(dotSize)
                    .clip(CircleShape)
                    .background(Color(parseHexColorInt(hex)))
            )
        }
    }
}

@Composable
fun HomePodHeroCard(
    uiState: LumaUiState,
    compact: Boolean,
    modifier: Modifier = Modifier
) {
    val snap = uiState.snapshot
    val previewColors = snap.previewHexColors()
    val activeDevice = remember(snap.devices, snap.activeDeviceId) {
        snap.devices.firstOrNull { it.id == snap.activeDeviceId }
            ?: snap.devices.firstOrNull { it.connected }
    }
    val preferredDevice = remember(snap.devices, snap.lastConnectedId, snap.activeDeviceId) {
        activeDevice
            ?: snap.devices.firstOrNull { it.id == snap.lastConnectedId }
            ?: snap.devices.firstOrNull()
    }
    val context = LocalContext.current
    val artworkKind = remember(
        snap.connected,
        activeDevice?.model,
        activeDevice?.name,
        activeDevice?.manual,
        snap.activeDeviceName
    ) {
        HomePodArtworkKind.forState(
            connected = snap.connected,
            model = activeDevice?.model,
            deviceName = activeDevice?.name?.ifBlank { snap.activeDeviceName } ?: snap.activeDeviceName,
            manual = activeDevice?.manual == true
        )
    }

    val isMagisk = uiState.backendMode == BackendMode.MAGISK
    val statusText: String
    val statusColor: Color
    when {
        !uiState.engineReady -> {
            statusText = when {
                uiState.engineError.isNotBlank() -> stringResource(R.string.hero_status_service_error)
                uiState.backendMode == BackendMode.DETECTING -> stringResource(R.string.hero_status_detecting)
                isMagisk -> stringResource(R.string.hero_status_connecting_magisk)
                else -> stringResource(R.string.hero_status_starting_core)
            }
            statusColor = if (uiState.engineError.isNotBlank()) {
                MaterialTheme.colorScheme.error
            } else {
                MaterialTheme.colorScheme.secondary
            }
        }
        snap.connected && isMagisk && uiState.magiskRoute == "submix" -> {
            statusText = stringResource(R.string.hero_status_compat_streaming)
            statusColor = MaterialTheme.colorScheme.secondary
        }
        snap.connected && uiState.audioCaptureActive -> {
            statusText = stringResource(R.string.hero_status_streaming)
            statusColor = MaterialTheme.colorScheme.tertiary
        }
        snap.connected && isMagisk -> {
            statusText = stringResource(R.string.hero_status_connected_routing)
            statusColor = MaterialTheme.colorScheme.primary
        }
        snap.connected -> {
            statusText = stringResource(R.string.hero_status_connected_wait_capture)
            statusColor = MaterialTheme.colorScheme.primary
        }
        snap.reconnecting -> {
            statusText = stringResource(R.string.hero_status_reconnecting)
            statusColor = MaterialTheme.colorScheme.secondary
        }
        snap.busy -> {
            statusText = stringResource(R.string.hero_status_connecting)
            statusColor = MaterialTheme.colorScheme.primary
        }
        snap.autoConnectWaiting -> {
            statusText = stringResource(R.string.hero_status_waiting_last)
            statusColor = MaterialTheme.colorScheme.secondary
        }
        snap.takenOver -> {
            statusText = stringResource(R.string.hero_status_taken_over)
            statusColor = MaterialTheme.colorScheme.error
        }
        else -> {
            statusText = stringResource(
                if (isMagisk) R.string.hero_status_magisk_ready else R.string.hero_status_local_playback
            )
            statusColor = MaterialTheme.colorScheme.onSurfaceVariant
        }
    }

    val defaultDeviceName = stringResource(R.string.device_default_name)
    val titleText = when {
        snap.connected || snap.busy -> snap.activeDeviceName.ifBlank { preferredDevice?.displayName ?: defaultDeviceName }
        preferredDevice != null -> preferredDevice.displayName
        else -> defaultDeviceName
    }

    val lightModeShort = stringResource(snap.lightMode.shortLabelRes)
    val subtitleText = when {
        snap.connected && isMagisk && uiState.magiskRoute == "submix" ->
            stringResource(R.string.hero_subtitle_magisk_submix, lightModeShort)
        snap.connected && isMagisk && uiState.audioCaptureActive ->
            stringResource(R.string.hero_subtitle_magisk_policy, lightModeShort)
        snap.connected && uiState.audioCaptureActive ->
            stringResource(R.string.hero_subtitle_embedded_streaming, lightModeShort)
        snap.connected ->
            stringResource(R.string.hero_subtitle_connected, lightModeShort)
        preferredDevice != null ->
            buildString {
                append(LumaLocale.deviceModelDisplay(context, preferredDevice))
                if (preferredDevice.host.isNotBlank()) {
                    append(" · ")
                    append(preferredDevice.host)
                }
            }
        else -> stringResource(R.string.hero_subtitle_idle_prompt)
    }

    // Use a dark container for the HomePod stage so the obsidian mesh looks natural in both light & dark themes
    val stageColor = Color(0xFF14111D)

    Card(
        modifier = modifier,
        shape = RoundedCornerShape(28.dp),
        colors = CardDefaults.cardColors(containerColor = stageColor)
    ) {
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .padding(horizontal = 20.dp, vertical = if (compact) 18.dp else 24.dp),
            horizontalAlignment = Alignment.CenterHorizontally
        ) {
            // Status Pill
            Surface(
                shape = CircleShape,
                color = statusColor.copy(alpha = 0.16f)
            ) {
                Row(
                    modifier = Modifier.padding(horizontal = 12.dp, vertical = 6.dp),
                    verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.spacedBy(8.dp)
                ) {
                    Box(
                        modifier = Modifier
                            .size(8.dp)
                            .clip(CircleShape)
                            .background(statusColor)
                    )
                    Text(
                        text = statusText,
                        style = MaterialTheme.typography.labelMedium,
                        color = Color(0xFFF6F2FF),
                        fontWeight = FontWeight.Medium
                    )
                }
            }

            Spacer(Modifier.height(if (compact) 8.dp else 14.dp))

            val heroMaxWidth = when {
                compact && artworkKind == HomePodArtworkKind.DUO -> 236.dp
                compact -> 210.dp
                artworkKind == HomePodArtworkKind.DUO -> 300.dp
                else -> 290.dp
            }
            val heroWidthFraction = when {
                compact && artworkKind == HomePodArtworkKind.DUO -> 0.72f
                compact -> 0.62f
                artworkKind == HomePodArtworkKind.DUO -> 0.88f
                else -> 0.84f
            }
            HomePodArtwork(
                kind = artworkKind,
                hexColors = previewColors,
                lit = snap.isLit,
                backdropColor = stageColor,
                modifier = Modifier
                    .widthIn(max = heroMaxWidth)
                    .fillMaxWidth(heroWidthFraction)
            )

            Spacer(Modifier.height(if (compact) 6.dp else 10.dp))

            Text(
                text = titleText,
                style = if (compact) MaterialTheme.typography.titleLarge else MaterialTheme.typography.headlineSmall,
                color = Color(0xFFF8F5FF),
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
                textAlign = TextAlign.Center
            )

            Spacer(Modifier.height(4.dp))

            Text(
                text = subtitleText,
                style = MaterialTheme.typography.bodyMedium,
                color = Color(0xFFB9B2CC),
                maxLines = 2,
                overflow = TextOverflow.Ellipsis,
                textAlign = TextAlign.Center
            )

            // Unified active color-source pill below device title & connection info
            val track = snap.track
            val screenColors = snap.screenColors?.takeIf { it.size == 3 }
            val hasTrackMeta = track != null && (track.title.isNotBlank() || track.artist.isNotBlank())
            val showAlbumTrackPill = snap.lightMode == LightMode.ALBUM && hasTrackMeta
            val showScreenColorPill = screenColors != null &&
                (snap.lightMode == LightMode.SCREEN || (snap.lightMode == LightMode.ALBUM && !hasTrackMeta))

            if (showAlbumTrackPill) {
                val t = track!!
                val pillColors = when {
                    t.hasArtwork && t.colors.size == 3 -> t.colors
                    screenColors != null -> screenColors
                    t.colors.size == 3 -> t.colors
                    else -> null
                }
                Spacer(Modifier.height(12.dp))
                val nowPlayingFallback = stringResource(R.string.hero_now_playing_fallback)
                HeroColorSourcePill(
                    icon = LumaIcons.MusicNote,
                    label = buildString {
                        append(t.title.ifBlank { nowPlayingFallback })
                        if (t.artist.isNotBlank()) {
                            append(" · ")
                            append(t.artist)
                        }
                    },
                    colors = pillColors
                )
            } else if (showScreenColorPill) {
                Spacer(Modifier.height(12.dp))
                HeroColorSourcePill(
                    icon = LumaIcons.Screen,
                    label = stringResource(R.string.hero_screen_color_pill),
                    colors = screenColors
                )
            }
        }
    }
}

@Composable
private fun HeroColorSourcePill(
    icon: androidx.compose.ui.graphics.vector.ImageVector,
    label: String,
    colors: List<String>?
) {
    Surface(
        shape = RoundedCornerShape(16.dp),
        color = Color(0xFF231F32)
    ) {
        Row(
            modifier = Modifier.padding(horizontal = 12.dp, vertical = 8.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Icon(
                imageVector = icon,
                contentDescription = null,
                tint = Color(0xFFD0BAFF),
                modifier = Modifier.size(16.dp)
            )
            Spacer(Modifier.width(8.dp))
            Text(
                text = label,
                style = MaterialTheme.typography.bodySmall,
                color = Color(0xFFEDE7FA),
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
                modifier = Modifier.weight(1f, fill = false)
            )
            if (colors != null && colors.size == 3) {
                Spacer(Modifier.width(10.dp))
                ColorSwatchRow(hexColors = colors, dotSize = 10.dp, spacing = 4.dp)
            }
        }
    }
}
