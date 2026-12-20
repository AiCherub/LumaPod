// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.ui.screens

import androidx.compose.foundation.clickable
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
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.FilledTonalButton
import androidx.compose.material3.FilledTonalIconButton
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.RadioButton
import androidx.compose.material3.Slider
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.lumapod.R
import com.lumapod.model.BackendMode
import com.lumapod.model.LatencyPreset
import com.lumapod.model.LumaUiState
import com.lumapod.ui.components.LumaIcons
import com.lumapod.ui.theme.tvFocusRing
import kotlin.math.roundToInt

@Composable
fun AudioTab(
    uiState: LumaUiState,
    onSetLatency: (mode: String, latencyMs: Int) -> Unit,
    modifier: Modifier = Modifier
) {
    val snap = uiState.snapshot
    val isMagisk = uiState.backendMode == BackendMode.MAGISK
    val enabled = uiState.engineReady

    var draftCustomMs by remember { mutableIntStateOf(snap.latencyCustomMs) }
    LaunchedEffect(snap.latencyCustomMs) {
        draftCustomMs = snap.latencyCustomMs.coerceIn(LatencyPreset.MIN_MS, LatencyPreset.MAX_MS)
    }

    LazyColumn(
        modifier = modifier.fillMaxSize(),
        contentPadding = PaddingValues(horizontal = 20.dp, vertical = 16.dp),
        verticalArrangement = Arrangement.spacedBy(16.dp)
    ) {
        // Section 1: Connection Latency
        item(key = "sec_latency") {
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Row(
                    modifier = Modifier
                        .fillMaxWidth()
                        .padding(horizontal = 4.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    Text(
                        text = stringResource(R.string.audio_latency_section_title),
                        style = MaterialTheme.typography.titleSmall,
                        color = MaterialTheme.colorScheme.primary,
                        modifier = Modifier.weight(1f)
                    )
                    Surface(
                        shape = RoundedCornerShape(8.dp),
                        color = MaterialTheme.colorScheme.primaryContainer
                    ) {
                        Text(
                            text = LatencyPreset.formatMs(snap.latencyMs),
                            style = MaterialTheme.typography.labelMedium,
                            fontWeight = FontWeight.SemiBold,
                            color = MaterialTheme.colorScheme.onPrimaryContainer,
                            modifier = Modifier.padding(horizontal = 10.dp, vertical = 4.dp)
                        )
                    }
                }

                Card(
                    shape = RoundedCornerShape(24.dp),
                    colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surfaceContainerLow),
                    modifier = Modifier.fillMaxWidth()
                ) {
                    Column(modifier = Modifier.padding(vertical = 8.dp)) {
                        Text(
                            text = stringResource(R.string.audio_latency_hint),
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                            modifier = Modifier.padding(horizontal = 16.dp, vertical = 8.dp)
                        )
                        HorizontalDivider(modifier = Modifier.padding(horizontal = 12.dp))

                        val presets = listOf(
                            LatencyPreset.LOW,
                            LatencyPreset.BALANCED,
                            LatencyPreset.STANDARD,
                            LatencyPreset.STABLE
                        )
                        presets.forEachIndexed { idx, preset ->
                            if (idx > 0) {
                                HorizontalDivider(modifier = Modifier.padding(horizontal = 12.dp))
                            }
                            LatencyOptionRow(
                                title = stringResource(preset.labelRes),
                                subtitle = stringResource(preset.descRes),
                                valueLabel = LatencyPreset.formatMs(preset.defaultMs),
                                selected = snap.latencyMode == preset,
                                enabled = enabled,
                                onClick = { onSetLatency(preset.wire, preset.defaultMs) }
                            )
                        }

                        HorizontalDivider(modifier = Modifier.padding(horizontal = 12.dp))
                        LatencyOptionRow(
                            title = stringResource(LatencyPreset.CUSTOM.labelRes),
                            subtitle = stringResource(LatencyPreset.CUSTOM.descRes),
                            valueLabel = LatencyPreset.formatMs(draftCustomMs),
                            selected = snap.latencyMode == LatencyPreset.CUSTOM,
                            enabled = enabled,
                            onClick = { onSetLatency(LatencyPreset.CUSTOM.wire, draftCustomMs) }
                        )

                        // Custom latency adjustment controls (visible when custom mode is active)
                        if (snap.latencyMode == LatencyPreset.CUSTOM) {
                            Column(
                                modifier = Modifier
                                    .fillMaxWidth()
                                    .padding(horizontal = 16.dp, vertical = 10.dp),
                                verticalArrangement = Arrangement.spacedBy(8.dp)
                            ) {
                                Row(
                                    verticalAlignment = Alignment.CenterVertically,
                                    horizontalArrangement = Arrangement.spacedBy(10.dp),
                                    modifier = Modifier.fillMaxWidth()
                                ) {
                                    FilledTonalIconButton(
                                        onClick = {
                                            draftCustomMs = (draftCustomMs - 50)
                                                .coerceIn(LatencyPreset.MIN_MS, LatencyPreset.MAX_MS)
                                        },
                                        enabled = enabled && draftCustomMs > LatencyPreset.MIN_MS,
                                        modifier = Modifier
                                            .size(38.dp)
                                            .tvFocusRing(CircleShape)
                                    ) {
                                        Icon(
                                            imageVector = LumaIcons.Remove,
                                            contentDescription = stringResource(R.string.audio_latency_decrease),
                                            modifier = Modifier.size(18.dp)
                                        )
                                    }

                                    Slider(
                                        value = draftCustomMs.toFloat(),
                                        onValueChange = { raw ->
                                            val snapped = ((raw / 10f).roundToInt() * 10)
                                                .coerceIn(LatencyPreset.MIN_MS, LatencyPreset.MAX_MS)
                                            draftCustomMs = snapped
                                        },
                                        valueRange = LatencyPreset.MIN_MS.toFloat()..LatencyPreset.MAX_MS.toFloat(),
                                        enabled = enabled,
                                        modifier = Modifier.weight(1f)
                                    )

                                    FilledTonalIconButton(
                                        onClick = {
                                            draftCustomMs = (draftCustomMs + 50)
                                                .coerceIn(LatencyPreset.MIN_MS, LatencyPreset.MAX_MS)
                                        },
                                        enabled = enabled && draftCustomMs < LatencyPreset.MAX_MS,
                                        modifier = Modifier
                                            .size(38.dp)
                                            .tvFocusRing(CircleShape)
                                    ) {
                                        Icon(
                                            imageVector = Icons.Rounded.Add,
                                            contentDescription = stringResource(R.string.audio_latency_increase),
                                            modifier = Modifier.size(18.dp)
                                        )
                                    }
                                }

                                Row(
                                    modifier = Modifier.fillMaxWidth(),
                                    verticalAlignment = Alignment.CenterVertically
                                ) {
                                    Text(
                                        text = stringResource(
                                            R.string.audio_latency_custom_value,
                                            LatencyPreset.formatMs(draftCustomMs)
                                        ),
                                        style = MaterialTheme.typography.bodySmall,
                                        color = MaterialTheme.colorScheme.onSurfaceVariant,
                                        modifier = Modifier.weight(1f)
                                    )
                                    FilledTonalButton(
                                        onClick = { onSetLatency(LatencyPreset.CUSTOM.wire, draftCustomMs) },
                                        enabled = enabled && draftCustomMs != snap.latencyMs,
                                        modifier = Modifier.tvFocusRing(CircleShape, scaleOnFocus = 1f)
                                    ) {
                                        Text(stringResource(R.string.audio_latency_apply))
                                    }
                                }
                            }
                        }
                    }
                }
            }
        }

        // Section 2: Audio Stream Info
        item(key = "sec_audio_status") {
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Text(
                    text = stringResource(R.string.audio_status_section_title),
                    style = MaterialTheme.typography.titleSmall,
                    color = MaterialTheme.colorScheme.primary,
                    modifier = Modifier.padding(horizontal = 4.dp)
                )
                Card(
                    shape = RoundedCornerShape(24.dp),
                    colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surfaceContainerLow),
                    modifier = Modifier.fillMaxWidth()
                ) {
                    Column(
                        modifier = Modifier.padding(16.dp),
                        verticalArrangement = Arrangement.spacedBy(8.dp)
                    ) {
                        val forwardedSec = uiState.pcmFrames / 48000
                        val routeSummary = when {
                            isMagisk && uiState.magiskRoute == "policy" ->
                                stringResource(
                                    if (uiState.magiskVolumeLinked) R.string.settings_run_mode_magisk_policy_vol
                                    else R.string.settings_run_mode_magisk_policy,
                                    forwardedSec
                                )
                            isMagisk && uiState.magiskRoute == "submix" ->
                                stringResource(R.string.settings_run_mode_magisk_submix, forwardedSec)
                            isMagisk ->
                                stringResource(R.string.settings_run_mode_magisk_idle)
                            uiState.audioCaptureActive ->
                                stringResource(R.string.settings_run_mode_embedded_active, forwardedSec)
                            else ->
                                stringResource(R.string.settings_run_mode_embedded_idle)
                        }
                        Row(verticalAlignment = Alignment.CenterVertically) {
                            Icon(
                                imageVector = LumaIcons.GraphicEq,
                                contentDescription = null,
                                tint = MaterialTheme.colorScheme.onSurfaceVariant,
                                modifier = Modifier.size(20.dp)
                            )
                            Spacer(Modifier.width(12.dp))
                            Text(
                                text = routeSummary,
                                style = MaterialTheme.typography.bodyMedium,
                                color = MaterialTheme.colorScheme.onSurface
                            )
                        }
                        if (snap.receiverLatencyMs > 0) {
                            Text(
                                text = stringResource(
                                    R.string.audio_receiver_latency_fmt,
                                    LatencyPreset.formatMs(snap.receiverLatencyMs)
                                ),
                                style = MaterialTheme.typography.bodySmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant
                            )
                        }
                        Text(
                            text = stringResource(R.string.audio_stutter_tip),
                            style = MaterialTheme.typography.bodySmall,
                            color = MaterialTheme.colorScheme.onSurfaceVariant
                        )
                    }
                }
            }
        }

        item { Spacer(Modifier.height(16.dp)) }
    }
}

@Composable
private fun LatencyOptionRow(
    title: String,
    subtitle: String,
    valueLabel: String,
    selected: Boolean,
    enabled: Boolean,
    onClick: () -> Unit
) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .padding(horizontal = 4.dp)
            .tvFocusRing(RoundedCornerShape(16.dp), scaleOnFocus = 1f)
            .clip(RoundedCornerShape(16.dp))
            .clickable(enabled = enabled, onClick = onClick)
            .padding(horizontal = 12.dp, vertical = 12.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        RadioButton(
            selected = selected,
            onClick = null,
            enabled = enabled
        )
        Spacer(Modifier.width(12.dp))
        Column(modifier = Modifier.weight(1f)) {
            Text(
                text = title,
                style = MaterialTheme.typography.bodyLarge,
                fontWeight = if (selected) FontWeight.SemiBold else FontWeight.Normal,
                color = MaterialTheme.colorScheme.onSurface
            )
            Text(
                text = subtitle,
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant
            )
        }
        Spacer(Modifier.width(8.dp))
        Surface(
            shape = RoundedCornerShape(8.dp),
            color = if (selected) MaterialTheme.colorScheme.primaryContainer
            else MaterialTheme.colorScheme.surfaceContainerHigh
        ) {
            Text(
                text = valueLabel,
                style = MaterialTheme.typography.labelMedium,
                color = if (selected) MaterialTheme.colorScheme.onPrimaryContainer
                else MaterialTheme.colorScheme.onSurfaceVariant,
                modifier = Modifier.padding(horizontal = 8.dp, vertical = 4.dp)
            )
        }
    }
}
