// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.ui.screens

import android.os.Build
import androidx.compose.foundation.clickable
import androidx.compose.foundation.focusable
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
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.Delete
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material.icons.rounded.Warning
import androidx.compose.material3.AssistChip
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ElevatedCard
import androidx.compose.material3.FilledTonalButton
import androidx.compose.material3.FilledTonalIconButton
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedCard
import androidx.compose.material3.Slider
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.input.key.Key
import androidx.compose.ui.input.key.KeyEventType
import androidx.compose.ui.input.key.key
import androidx.compose.ui.input.key.onPreviewKeyEvent
import androidx.compose.ui.input.key.type
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.lumapod.R
import com.lumapod.i18n.LumaLocale
import com.lumapod.model.BackendMode
import com.lumapod.model.DeviceView
import com.lumapod.model.LumaUiState
import com.lumapod.ui.components.HomePodHeroCard
import com.lumapod.ui.components.LumaIcons
import com.lumapod.ui.theme.LocalIsTvMode
import com.lumapod.ui.theme.tvFocusRing
import kotlin.math.roundToInt

@Composable
fun DevicesTab(
    uiState: LumaUiState,
    showInlineHero: Boolean,
    onConnect: (DeviceView) -> Unit,
    onDisconnect: () -> Unit,
    onRequestAudioCapture: () -> Unit,
    onRefresh: () -> Unit,
    onOpenAddManual: () -> Unit,
    onRequestRemoveManual: (DeviceView) -> Unit,
    onVolumeChange: (Double) -> Unit,
    modifier: Modifier = Modifier
) {
    val snap = uiState.snapshot
    val isTv = LocalIsTvMode.current
    val context = LocalContext.current

    LazyColumn(
        modifier = modifier.fillMaxSize(),
        contentPadding = PaddingValues(horizontal = 20.dp, vertical = 16.dp),
        verticalArrangement = Arrangement.spacedBy(14.dp)
    ) {
        if (showInlineHero) {
            item(key = "hero") {
                HomePodHeroCard(
                    uiState = uiState,
                    compact = true,
                    modifier = Modifier.fillMaxWidth()
                )
            }
        }

        // Error or Capture Alert Banner
        val resolvedSnapError = LumaLocale.resolveSnapshotError(context, snap)
        val bannerError = uiState.engineError.ifBlank {
            uiState.audioCaptureError.ifBlank { resolvedSnapError }
        }
        if (bannerError.isNotBlank()) {
            item(key = "error_banner") {
                Surface(
                    shape = RoundedCornerShape(18.dp),
                    color = MaterialTheme.colorScheme.errorContainer,
                    modifier = Modifier.fillMaxWidth()
                ) {
                    Row(
                        modifier = Modifier.padding(14.dp),
                        verticalAlignment = Alignment.CenterVertically,
                        horizontalArrangement = Arrangement.spacedBy(10.dp)
                    ) {
                        Icon(
                            imageVector = Icons.Rounded.Warning,
                            contentDescription = null,
                            tint = MaterialTheme.colorScheme.onErrorContainer
                        )
                        Text(
                            text = bannerError,
                            style = MaterialTheme.typography.bodyMedium,
                            color = MaterialTheme.colorScheme.onErrorContainer,
                            modifier = Modifier.weight(1f)
                        )
                    }
                }
            }
        }

        // Active Session & Volume Control Card
        if (snap.connected || snap.busy) {
            item(key = "active_session") {
                ActiveSessionCard(
                    uiState = uiState,
                    isTv = isTv,
                    onDisconnect = onDisconnect,
                    onRequestAudioCapture = onRequestAudioCapture,
                    onVolumeChange = onVolumeChange
                )
            }
        }

        // Section Header: Discovered & Manual HomePods
        item(key = "devices_header") {
            Row(
                modifier = Modifier.fillMaxWidth(),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.SpaceBetween
            ) {
                Column(modifier = Modifier.weight(1f)) {
                    Text(
                        text = stringResource(R.string.devices_section_title),
                        style = MaterialTheme.typography.titleMedium
                    )
                    Text(
                        text = if (snap.devices.isEmpty()) stringResource(R.string.devices_subtitle_scanning)
                        else stringResource(R.string.devices_subtitle_found, snap.devices.size),
                        style = MaterialTheme.typography.bodySmall,
                        color = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                }
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    FilledTonalButton(
                        onClick = onRefresh,
                        modifier = Modifier.tvFocusRing(CircleShape),
                        contentPadding = PaddingValues(horizontal = 14.dp, vertical = 8.dp)
                    ) {
                        Icon(Icons.Rounded.Refresh, contentDescription = null, modifier = Modifier.size(18.dp))
                        Spacer(Modifier.width(6.dp))
                        Text(stringResource(R.string.devices_btn_scan))
                    }
                    Button(
                        onClick = onOpenAddManual,
                        modifier = Modifier.tvFocusRing(CircleShape),
                        contentPadding = PaddingValues(horizontal = 14.dp, vertical = 8.dp)
                    ) {
                        Icon(Icons.Rounded.Add, contentDescription = null, modifier = Modifier.size(18.dp))
                        Spacer(Modifier.width(6.dp))
                        Text(stringResource(R.string.devices_btn_add_ip))
                    }
                }
            }
        }

        if (snap.devices.isEmpty()) {
            item(key = "empty_devices") {
                OutlinedCard(
                    shape = RoundedCornerShape(22.dp),
                    modifier = Modifier.fillMaxWidth()
                ) {
                    Column(
                        modifier = Modifier
                            .fillMaxWidth()
                            .padding(24.dp),
                        horizontalAlignment = Alignment.CenterHorizontally,
                        verticalArrangement = Arrangement.spacedBy(10.dp)
                    ) {
                        Icon(
                            imageVector = LumaIcons.Speaker,
                            contentDescription = null,
                            tint = MaterialTheme.colorScheme.primary,
                            modifier = Modifier.size(40.dp)
                        )
                        Text(
                            text = stringResource(R.string.devices_empty_title),
                            style = MaterialTheme.typography.titleMedium
                        )
                        Text(
                            text = stringResource(R.string.devices_empty_desc),
                            style = MaterialTheme.typography.bodyMedium,
                            color = MaterialTheme.colorScheme.onSurfaceVariant
                        )
                        Spacer(Modifier.height(4.dp))
                        Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                            FilledTonalButton(
                                onClick = onRefresh,
                                modifier = Modifier.tvFocusRing(CircleShape)
                            ) {
                                Text(stringResource(R.string.devices_btn_rescan))
                            }
                            Button(
                                onClick = onOpenAddManual,
                                modifier = Modifier.tvFocusRing(CircleShape)
                            ) {
                                Text(stringResource(R.string.devices_btn_manual_ip))
                            }
                        }
                    }
                }
            }
        } else {
            items(snap.devices, key = { it.id }) { dev ->
                DeviceRowCard(
                    device = dev,
                    engineBusy = snap.busy,
                    onClick = {
                        if (dev.connected || dev.connecting) onDisconnect() else onConnect(dev)
                    },
                    onRemoveManual = if (dev.manual && !dev.connected && !dev.connecting) {
                        { onRequestRemoveManual(dev) }
                    } else null
                )
            }
        }

        item { Spacer(Modifier.height(12.dp)) }
    }
}

@Composable
fun ActiveSessionCard(
    uiState: LumaUiState,
    isTv: Boolean,
    onDisconnect: () -> Unit,
    onRequestAudioCapture: () -> Unit,
    onVolumeChange: (Double) -> Unit,
    modifier: Modifier = Modifier
) {
    val snap = uiState.snapshot
    var sliderValue by remember { mutableFloatStateOf(snap.activeVolume.toFloat().coerceIn(0f, 100f)) }
    var dragging by remember { mutableStateOf(false) }
    var savedNonZeroVolume by remember { mutableFloatStateOf(50f) }

    LaunchedEffect(snap.activeVolume, dragging) {
        if (!dragging) {
            val v = snap.activeVolume.toFloat().coerceIn(0f, 100f)
            sliderValue = v
            if (v > 0f) savedNonZeroVolume = v
        }
    }

    fun stepVolume(delta: Int) {
        val next = (sliderValue.roundToInt() + delta).coerceIn(0, 100).toFloat()
        sliderValue = next
        if (next > 0f) savedNonZeroVolume = next
        onVolumeChange(next.toDouble())
    }

    fun toggleMute() {
        if (sliderValue > 0.5f) {
            savedNonZeroVolume = sliderValue
            sliderValue = 0f
            onVolumeChange(0.0)
        } else {
            val restore = savedNonZeroVolume.coerceIn(10f, 100f)
            sliderValue = restore
            onVolumeChange(restore.toDouble())
        }
    }

    ElevatedCard(
        shape = RoundedCornerShape(24.dp),
        colors = CardDefaults.elevatedCardColors(
            containerColor = MaterialTheme.colorScheme.surfaceContainerHigh
        ),
        modifier = modifier.fillMaxWidth()
    ) {
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .padding(18.dp),
            verticalArrangement = Arrangement.spacedBy(14.dp)
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.SpaceBetween
            ) {
                Row(
                    verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.spacedBy(10.dp),
                    modifier = Modifier.weight(1f)
                ) {
                    if (snap.connected) {
                        Icon(
                            imageVector = LumaIcons.GraphicEq,
                            contentDescription = null,
                            tint = MaterialTheme.colorScheme.tertiary
                        )
                    } else {
                        CircularProgressIndicator(
                            modifier = Modifier.size(20.dp),
                            strokeWidth = 2.5.dp
                        )
                    }
                    Column {
                        val isMagisk = uiState.backendMode == BackendMode.MAGISK
                        Text(
                            text = snap.activeDeviceName.ifBlank { stringResource(R.string.device_default_name) },
                            style = MaterialTheme.typography.titleMedium,
                            maxLines = 1,
                            overflow = TextOverflow.Ellipsis
                        )
                        Text(
                            text = when {
                                snap.connected && isMagisk && uiState.magiskRoute == "submix" ->
                                    stringResource(R.string.session_status_magisk_submix)
                                snap.connected && isMagisk && uiState.audioCaptureActive ->
                                    stringResource(
                                        if (uiState.magiskVolumeLinked) R.string.session_status_magisk_streaming_vol
                                        else R.string.session_status_magisk_streaming
                                    )
                                snap.connected && isMagisk -> stringResource(R.string.session_status_magisk_routing)
                                snap.connected && uiState.audioCaptureActive ->
                                    stringResource(R.string.session_status_embedded_streaming)
                                snap.connected && Build.VERSION.SDK_INT < Build.VERSION_CODES.Q ->
                                    stringResource(R.string.session_status_light_only)
                                snap.connected -> stringResource(R.string.session_status_need_capture)
                                snap.reconnecting -> stringResource(R.string.session_status_reconnecting)
                                else -> stringResource(R.string.session_status_establishing)
                            },
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant
                        )
                    }
                }
                Spacer(Modifier.width(8.dp))
                FilledTonalButton(
                    onClick = onDisconnect,
                    colors = ButtonDefaults.filledTonalButtonColors(
                        containerColor = MaterialTheme.colorScheme.errorContainer,
                        contentColor = MaterialTheme.colorScheme.onErrorContainer
                    ),
                    modifier = Modifier.tvFocusRing(CircleShape)
                ) {
                    Icon(LumaIcons.LinkOff, contentDescription = null, modifier = Modifier.size(18.dp))
                    Spacer(Modifier.width(6.dp))
                    Text(stringResource(if (snap.connected) R.string.action_disconnect else R.string.action_cancel))
                }
            }

            if (snap.connected && !uiState.audioCaptureActive && uiState.backendMode == BackendMode.EMBEDDED &&
                Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q
            ) {
                Surface(
                    shape = RoundedCornerShape(14.dp),
                    color = MaterialTheme.colorScheme.secondaryContainer,
                    modifier = Modifier.fillMaxWidth()
                ) {
                    Row(
                        modifier = Modifier.padding(horizontal = 12.dp, vertical = 10.dp),
                        verticalAlignment = Alignment.CenterVertically,
                        horizontalArrangement = Arrangement.SpaceBetween
                    ) {
                        Text(
                            text = stringResource(R.string.session_capture_inactive_banner),
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSecondaryContainer,
                            modifier = Modifier.weight(1f)
                        )
                        Spacer(Modifier.width(8.dp))
                        Button(
                            onClick = onRequestAudioCapture,
                            modifier = Modifier.tvFocusRing(CircleShape),
                            contentPadding = PaddingValues(horizontal = 12.dp, vertical = 6.dp)
                        ) {
                            Text(stringResource(R.string.session_btn_enable_capture))
                        }
                    }
                }
            }

            // Volume Control Row (Touch Slider + Buttons + TV D-pad Left/Right 2% step!)
            if (snap.connected) {
                Surface(
                    shape = RoundedCornerShape(18.dp),
                    color = MaterialTheme.colorScheme.surfaceContainer,
                    modifier = Modifier
                        .fillMaxWidth()
                        .tvFocusRing(
                            shape = RoundedCornerShape(18.dp),
                            scaleOnFocus = 1f,
                            focusedTintAlpha = 0.06f
                        )
                        .onPreviewKeyEvent { event ->
                            if (event.type == KeyEventType.KeyDown) {
                                when (event.key) {
                                    Key.DirectionLeft -> { stepVolume(-2); true }
                                    Key.DirectionRight -> { stepVolume(2); true }
                                    Key.DirectionCenter, Key.Enter -> { toggleMute(); true }
                                    else -> false
                                }
                            } else false
                        }
                        .focusable()
                ) {
                    Column(
                        modifier = Modifier
                            .fillMaxWidth()
                            .padding(horizontal = 12.dp, vertical = 10.dp),
                        verticalArrangement = Arrangement.spacedBy(4.dp)
                    ) {
                        Row(
                            modifier = Modifier.fillMaxWidth(),
                            verticalAlignment = Alignment.CenterVertically,
                            horizontalArrangement = Arrangement.SpaceBetween
                        ) {
                            Row(
                                verticalAlignment = Alignment.CenterVertically,
                                horizontalArrangement = Arrangement.spacedBy(6.dp)
                            ) {
                                IconButton(
                                    onClick = ::toggleMute,
                                    modifier = Modifier
                                        .size(36.dp)
                                        .tvFocusRing(CircleShape)
                                ) {
                                    Icon(
                                        imageVector = if (sliderValue < 0.5f) LumaIcons.VolumeOff
                                        else LumaIcons.VolumeUp,
                                        contentDescription = stringResource(R.string.session_cd_toggle_mute)
                                    )
                                }
                                Text(
                                    text = stringResource(R.string.session_volume_label),
                                    style = MaterialTheme.typography.labelLarge
                                )
                            }
                            Row(
                                verticalAlignment = Alignment.CenterVertically,
                                horizontalArrangement = Arrangement.spacedBy(6.dp)
                            ) {
                                FilledTonalIconButton(
                                    onClick = { stepVolume(-2) },
                                    modifier = Modifier
                                        .size(32.dp)
                                        .tvFocusRing(CircleShape)
                                ) {
                                    Icon(
                                        LumaIcons.Remove,
                                        contentDescription = stringResource(R.string.session_cd_vol_down),
                                        modifier = Modifier.size(16.dp)
                                    )
                                }
                                Text(
                                    text = "${sliderValue.roundToInt()}%",
                                    style = MaterialTheme.typography.titleMedium,
                                    fontWeight = FontWeight.Bold,
                                    color = MaterialTheme.colorScheme.primary
                                )
                                FilledTonalIconButton(
                                    onClick = { stepVolume(2) },
                                    modifier = Modifier
                                        .size(32.dp)
                                        .tvFocusRing(CircleShape)
                                ) {
                                    Icon(
                                        Icons.Rounded.Add,
                                        contentDescription = stringResource(R.string.session_cd_vol_up),
                                        modifier = Modifier.size(16.dp)
                                    )
                                }
                            }
                        }

                        Slider(
                            value = sliderValue,
                            onValueChange = {
                                dragging = true
                                sliderValue = it
                            },
                            onValueChangeFinished = {
                                dragging = false
                                onVolumeChange(sliderValue.toDouble())
                            },
                            valueRange = 0f..100f,
                            modifier = Modifier.fillMaxWidth()
                        )

                        val volumeHint = when {
                            uiState.backendMode == BackendMode.MAGISK && uiState.magiskVolumeLinked ->
                                stringResource(R.string.session_volume_hint_magisk)
                            isTv ->
                                stringResource(R.string.session_volume_hint_tv)
                            else -> ""
                        }
                        if (volumeHint.isNotBlank()) {
                            Text(
                                text = volumeHint,
                                style = MaterialTheme.typography.labelSmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant
                            )
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun DeviceRowCard(
    device: DeviceView,
    engineBusy: Boolean,
    onClick: () -> Unit,
    onRemoveManual: (() -> Unit)?
) {
    val context = LocalContext.current
    val active = device.connected || device.connecting
    val containerColor = when {
        device.connected -> MaterialTheme.colorScheme.primaryContainer.copy(alpha = 0.65f)
        device.connecting -> MaterialTheme.colorScheme.secondaryContainer.copy(alpha = 0.65f)
        else -> MaterialTheme.colorScheme.surfaceContainerLow
    }

    Card(
        shape = RoundedCornerShape(20.dp),
        colors = CardDefaults.cardColors(containerColor = containerColor),
        modifier = Modifier
            .fillMaxWidth()
            .tvFocusRing(
                shape = RoundedCornerShape(20.dp),
                scaleOnFocus = 1f,
                focusedTintAlpha = 0.06f
            )
            .clip(RoundedCornerShape(20.dp))
            .clickable(enabled = active || (!engineBusy && device.online), onClick = onClick)
    ) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(horizontal = 16.dp, vertical = 14.dp),
            verticalAlignment = Alignment.CenterVertically
        ) {
            Surface(
                shape = CircleShape,
                color = if (active) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.surfaceContainerHighest,
                modifier = Modifier.size(44.dp)
            ) {
                Icon(
                    imageVector = if (device.stereo) LumaIcons.SpeakerGroup else LumaIcons.Speaker,
                    contentDescription = null,
                    tint = if (active) MaterialTheme.colorScheme.onPrimary else MaterialTheme.colorScheme.onSurfaceVariant,
                    modifier = Modifier.padding(10.dp)
                )
            }

            Spacer(Modifier.width(14.dp))

            Column(modifier = Modifier.weight(1f)) {
                Row(
                    verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.spacedBy(6.dp)
                ) {
                    Text(
                        text = device.displayName,
                        style = MaterialTheme.typography.titleMedium,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis,
                        modifier = Modifier.weight(1f, fill = false)
                    )
                    if (device.stereo) {
                        SmallTag(stringResource(R.string.device_tag_stereo))
                    }
                    if (device.manual) {
                        SmallTag(stringResource(R.string.device_tag_manual))
                    }
                }
                Spacer(Modifier.height(2.dp))
                Text(
                    text = buildString {
                        append(LumaLocale.deviceModelDisplay(context, device))
                        if (device.host.isNotBlank()) {
                            append(" · ")
                            append(device.host)
                            if (device.port != 0 && device.port != 7000) {
                                append(":${device.port}")
                            }
                        }
                        if (device.firmware.isNotBlank()) {
                            append(" · v${device.firmware}")
                        }
                    },
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis
                )
            }

            Spacer(Modifier.width(8.dp))

            if (onRemoveManual != null) {
                IconButton(
                    onClick = onRemoveManual,
                    modifier = Modifier.tvFocusRing(CircleShape)
                ) {
                    Icon(
                        imageVector = Icons.Rounded.Delete,
                        contentDescription = stringResource(R.string.device_cd_remove_manual),
                        tint = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                }
            }

            val badgeText = when {
                device.connected -> stringResource(R.string.device_badge_connected)
                device.connecting -> stringResource(R.string.device_badge_connecting)
                !device.online -> stringResource(R.string.device_badge_offline)
                else -> stringResource(R.string.device_badge_connect)
            }
            AssistChip(
                onClick = onClick,
                enabled = active || (!engineBusy && device.online),
                label = { Text(badgeText) },
                modifier = Modifier.tvFocusRing(RoundedCornerShape(10.dp))
            )
        }
    }
}

@Composable
private fun SmallTag(text: String) {
    Surface(
        shape = RoundedCornerShape(6.dp),
        color = MaterialTheme.colorScheme.secondaryContainer
    ) {
        Text(
            text = text,
            style = MaterialTheme.typography.labelSmall,
            color = MaterialTheme.colorScheme.onSecondaryContainer,
            modifier = Modifier.padding(horizontal = 6.dp, vertical = 2.dp)
        )
    }
}
