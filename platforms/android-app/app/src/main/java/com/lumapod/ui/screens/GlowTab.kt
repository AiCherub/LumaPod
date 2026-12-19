// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.ui.screens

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
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Check
import androidx.compose.material3.Button
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.FilledTonalButton
import androidx.compose.material3.FilterChip
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import com.lumapod.R
import com.lumapod.i18n.LumaLocale
import com.lumapod.model.BackendMode
import com.lumapod.model.LightMode
import com.lumapod.model.LumaUiState
import com.lumapod.model.Preset
import com.lumapod.ui.components.ColorSwatchRow
import com.lumapod.ui.components.HomePodHeroCard
import com.lumapod.ui.components.LumaIcons
import com.lumapod.ui.theme.tvFocusRing

@OptIn(ExperimentalLayoutApi::class)
@Composable
fun GlowTab(
    uiState: LumaUiState,
    showInlineHero: Boolean,
    presetColumns: Int,
    onSelectMode: (LightMode) -> Unit,
    onSelectPreset: (Preset) -> Unit,
    onOpenCustomColors: () -> Unit,
    onPickCustomImage: () -> Unit,
    onOpenNotificationAccess: () -> Unit,
    modifier: Modifier = Modifier
) {
    val snap = uiState.snapshot

    LazyColumn(
        modifier = modifier.fillMaxSize(),
        contentPadding = PaddingValues(horizontal = 20.dp, vertical = 16.dp),
        verticalArrangement = Arrangement.spacedBy(16.dp)
    ) {
        if (showInlineHero) {
            item(key = "glow_hero") {
                HomePodHeroCard(
                    uiState = uiState,
                    compact = true,
                    modifier = Modifier.fillMaxWidth()
                )
            }
        }

        // 1. Light Mode Selector Chips
        item(key = "mode_selector") {
            Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                Text(
                    text = stringResource(R.string.glow_mode_title),
                    style = MaterialTheme.typography.titleMedium
                )
                FlowRow(
                    horizontalArrangement = Arrangement.spacedBy(8.dp),
                    verticalArrangement = Arrangement.spacedBy(8.dp)
                ) {
                    modeChipSpec().forEach { (mode, icon) ->
                        val selected = snap.lightMode == mode
                        FilterChip(
                            selected = selected,
                            onClick = {
                                if (mode == LightMode.CUSTOM_IMAGE && !snap.hasCustomImage) {
                                    onPickCustomImage()
                                } else {
                                    onSelectMode(mode)
                                }
                            },
                            label = { Text(stringResource(mode.shortLabelRes)) },
                            leadingIcon = {
                                Icon(
                                    imageVector = if (selected) Icons.Rounded.Check else icon,
                                    contentDescription = null,
                                    modifier = Modifier.size(18.dp)
                                )
                            },
                            modifier = Modifier.tvFocusRing(RoundedCornerShape(10.dp))
                        )
                    }
                }
            }
        }

        // 2. Contextual Status Card (Album / Screen / Custom Image)
        item(key = "mode_context") {
            when (snap.lightMode) {
                LightMode.ALBUM -> AlbumContextCard(
                    uiState = uiState,
                    onOpenNotificationAccess = onOpenNotificationAccess
                )
                LightMode.SCREEN -> ScreenContextCard(uiState = uiState)
                LightMode.CUSTOM_IMAGE -> CustomImageCard(
                    uiState = uiState,
                    onPickCustomImage = onPickCustomImage
                )
                LightMode.OFF -> {
                    Surface(
                        shape = RoundedCornerShape(18.dp),
                        color = MaterialTheme.colorScheme.surfaceContainerHigh,
                        modifier = Modifier.fillMaxWidth()
                    ) {
                        Row(
                            modifier = Modifier.padding(16.dp),
                            verticalAlignment = Alignment.CenterVertically,
                            horizontalArrangement = Arrangement.SpaceBetween
                        ) {
                            Column(modifier = Modifier.weight(1f)) {
                                Text(
                                    stringResource(R.string.glow_off_title),
                                    style = MaterialTheme.typography.titleSmall
                                )
                                Text(
                                    text = stringResource(R.string.glow_off_desc),
                                    style = MaterialTheme.typography.bodySmall,
                                    color = MaterialTheme.colorScheme.onSurfaceVariant
                                )
                            }
                            Spacer(Modifier.width(12.dp))
                            FilledTonalButton(
                                onClick = {
                                    val restore = if (snap.screenBeforeOff) LightMode.SCREEN else LightMode.PRESET
                                    onSelectMode(restore)
                                },
                                modifier = Modifier.tvFocusRing(CircleShape)
                            ) {
                                Text(stringResource(R.string.glow_off_restore))
                            }
                        }
                    }
                }
                else -> Unit
            }
        }

        // 3. 16 Curated Presets Grid
        item(key = "presets_header") {
            Text(
                text = stringResource(R.string.glow_presets_title),
                style = MaterialTheme.typography.titleMedium
            )
        }

        val rows = uiState.presets.chunked(presetColumns.coerceAtLeast(2))
        items(rows.size, key = { "preset_row_$it" }) { rowIdx ->
            val rowItems = rows[rowIdx]
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(10.dp)
            ) {
                rowItems.forEach { preset ->
                    val selected = snap.lightMode == LightMode.PRESET && snap.presetId == preset.id
                    PresetCard(
                        preset = preset,
                        selected = selected,
                        onClick = { onSelectPreset(preset) },
                        modifier = Modifier.weight(1f)
                    )
                }
                repeat(presetColumns.coerceAtLeast(2) - rowItems.size) {
                    Spacer(Modifier.weight(1f))
                }
            }
        }

        // 4. Custom 3-Color & Custom Image Cards
        item(key = "custom_section") {
            Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                Text(
                    text = stringResource(R.string.glow_custom_title),
                    style = MaterialTheme.typography.titleMedium
                )
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.spacedBy(10.dp)
                ) {
                    Card(
                        shape = RoundedCornerShape(20.dp),
                        colors = CardDefaults.cardColors(
                            containerColor = if (snap.lightMode == LightMode.CUSTOM_COLOR)
                                MaterialTheme.colorScheme.primaryContainer.copy(alpha = 0.7f)
                            else MaterialTheme.colorScheme.surfaceContainerLow
                        ),
                        modifier = Modifier
                            .weight(1f)
                            .tvFocusRing(RoundedCornerShape(20.dp))
                            .clip(RoundedCornerShape(20.dp))
                            .clickable(onClick = onOpenCustomColors)
                    ) {
                        Column(
                            modifier = Modifier.padding(16.dp),
                            verticalArrangement = Arrangement.spacedBy(10.dp)
                        ) {
                            Row(
                                verticalAlignment = Alignment.CenterVertically,
                                horizontalArrangement = Arrangement.spacedBy(8.dp)
                            ) {
                                Icon(LumaIcons.Palette, contentDescription = null, tint = MaterialTheme.colorScheme.primary)
                                Text(
                                    stringResource(R.string.glow_custom_colors_card),
                                    style = MaterialTheme.typography.titleSmall
                                )
                            }
                            ColorSwatchRow(hexColors = snap.colors, dotSize = 18.dp, spacing = 8.dp)
                            Text(
                                text = snap.colors.joinToString(" · "),
                                style = MaterialTheme.typography.labelSmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                                maxLines = 1,
                                overflow = TextOverflow.Ellipsis
                            )
                        }
                    }

                    Card(
                        shape = RoundedCornerShape(20.dp),
                        colors = CardDefaults.cardColors(
                            containerColor = if (snap.lightMode == LightMode.CUSTOM_IMAGE)
                                MaterialTheme.colorScheme.primaryContainer.copy(alpha = 0.7f)
                            else MaterialTheme.colorScheme.surfaceContainerLow
                        ),
                        modifier = Modifier
                            .weight(1f)
                            .tvFocusRing(RoundedCornerShape(20.dp))
                            .clip(RoundedCornerShape(20.dp))
                            .clickable(onClick = onPickCustomImage)
                    ) {
                        Column(
                            modifier = Modifier.padding(16.dp),
                            verticalArrangement = Arrangement.spacedBy(10.dp)
                        ) {
                            Row(
                                verticalAlignment = Alignment.CenterVertically,
                                horizontalArrangement = Arrangement.spacedBy(8.dp)
                            ) {
                                Icon(LumaIcons.Image, contentDescription = null, tint = MaterialTheme.colorScheme.secondary)
                                Text(
                                    stringResource(R.string.glow_import_image_card),
                                    style = MaterialTheme.typography.titleSmall
                                )
                            }
                            if (snap.hasCustomImage && snap.customImageColors.size == 3) {
                                ColorSwatchRow(hexColors = snap.customImageColors, dotSize = 18.dp, spacing = 8.dp)
                            }
                            Text(
                                text = if (snap.hasCustomImage) {
                                    snap.customImageName.ifBlank { stringResource(R.string.glow_custom_image_imported) }
                                } else {
                                    stringResource(R.string.glow_custom_image_formats)
                                },
                                style = MaterialTheme.typography.labelSmall,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                                maxLines = 1,
                                overflow = TextOverflow.Ellipsis
                            )
                        }
                    }
                }
            }
        }

        item { Spacer(Modifier.height(12.dp)) }
    }
}

@Composable
private fun PresetCard(
    preset: Preset,
    selected: Boolean,
    onClick: () -> Unit,
    modifier: Modifier = Modifier
) {
    val context = LocalContext.current
    val presetName = LumaLocale.presetDisplayName(context, preset)
    Card(
        shape = RoundedCornerShape(18.dp),
        colors = CardDefaults.cardColors(
            containerColor = if (selected) MaterialTheme.colorScheme.primaryContainer
            else MaterialTheme.colorScheme.surfaceContainerLow
        ),
        modifier = modifier
            .tvFocusRing(RoundedCornerShape(18.dp))
            .clip(RoundedCornerShape(18.dp))
            .clickable(onClick = onClick)
    ) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(horizontal = 14.dp, vertical = 14.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(10.dp)
        ) {
            ColorSwatchRow(hexColors = preset.colors, dotSize = 14.dp, spacing = 5.dp)
            Text(
                text = presetName,
                style = MaterialTheme.typography.titleSmall,
                fontWeight = if (selected) FontWeight.Bold else FontWeight.Medium,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
                modifier = Modifier.weight(1f)
            )
            if (selected) {
                Icon(
                    imageVector = Icons.Rounded.Check,
                    contentDescription = stringResource(R.string.action_selected),
                    tint = MaterialTheme.colorScheme.primary,
                    modifier = Modifier.size(18.dp)
                )
            }
        }
    }
}

@Composable
private fun AlbumContextCard(
    uiState: LumaUiState,
    onOpenNotificationAccess: () -> Unit
) {
    val snap = uiState.snapshot
    val track = snap.track
    Surface(
        shape = RoundedCornerShape(18.dp),
        color = MaterialTheme.colorScheme.surfaceContainerHigh,
        modifier = Modifier.fillMaxWidth()
    ) {
        Column(
            modifier = Modifier.padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(8.dp)
        ) {
            Row(
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.SpaceBetween,
                modifier = Modifier.fillMaxWidth()
            ) {
                Text(stringResource(R.string.glow_album_card_title), style = MaterialTheme.typography.titleSmall)
                if (!uiState.notificationAccessGranted) {
                    Button(
                        onClick = onOpenNotificationAccess,
                        modifier = Modifier.tvFocusRing(CircleShape),
                        contentPadding = PaddingValues(horizontal = 12.dp, vertical = 6.dp)
                    ) {
                        Text(stringResource(R.string.glow_album_btn_grant))
                    }
                }
            }
            val desc = when {
                !uiState.notificationAccessGranted ->
                    stringResource(R.string.glow_album_no_permission)
                track != null && track.hasArtwork -> {
                    val trackTitle = track.title.ifBlank { stringResource(R.string.glow_album_unknown_track) }
                    val label = if (track.artist.isNotBlank()) "$trackTitle · ${track.artist}" else trackTitle
                    stringResource(R.string.glow_album_current_cover, label)
                }
                snap.screenColors != null ->
                    stringResource(R.string.glow_album_fallback_screen)
                else ->
                    stringResource(R.string.glow_album_ready)
            }
            Text(
                text = desc,
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant
            )
        }
    }
}

@Composable
private fun ScreenContextCard(uiState: LumaUiState) {
    val snap = uiState.snapshot
    val isMagisk = uiState.backendMode == BackendMode.MAGISK
    Surface(
        shape = RoundedCornerShape(18.dp),
        color = MaterialTheme.colorScheme.surfaceContainerHigh,
        modifier = Modifier.fillMaxWidth()
    ) {
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(4.dp)
        ) {
            Text(stringResource(R.string.glow_screen_card_title), style = MaterialTheme.typography.titleSmall)
            Text(
                text = when {
                    isMagisk && uiState.magiskScreenError.isNotBlank() ->
                        uiState.magiskScreenError
                    isMagisk && snap.connected ->
                        stringResource(R.string.glow_screen_magisk_active, uiState.screenSamples)
                    isMagisk ->
                        stringResource(R.string.glow_screen_magisk_idle)
                    uiState.screenCaptureActive ->
                        stringResource(R.string.glow_screen_embedded_active, uiState.screenSamples)
                    snap.connected ->
                        stringResource(R.string.glow_screen_embedded_need_capture)
                    else ->
                        stringResource(R.string.glow_screen_embedded_idle)
                },
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant
            )
        }
    }
}

@Composable
private fun CustomImageCard(
    uiState: LumaUiState,
    onPickCustomImage: () -> Unit
) {
    val snap = uiState.snapshot
    Surface(
        shape = RoundedCornerShape(18.dp),
        color = MaterialTheme.colorScheme.surfaceContainerHigh,
        modifier = Modifier.fillMaxWidth()
    ) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(16.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.SpaceBetween
        ) {
            Column(modifier = Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Text(
                    text = snap.customImageName.ifBlank { stringResource(R.string.glow_custom_image_title_fallback) },
                    style = MaterialTheme.typography.titleSmall,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis
                )
                Text(
                    text = stringResource(R.string.glow_custom_image_desc),
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
            Spacer(Modifier.width(12.dp))
            FilledTonalButton(
                onClick = onPickCustomImage,
                modifier = Modifier.tvFocusRing(CircleShape)
            ) {
                Text(stringResource(R.string.glow_custom_image_replace))
            }
        }
    }
}

private fun modeChipSpec(): List<Pair<LightMode, ImageVector>> = listOf(
    LightMode.ALBUM to LumaIcons.Album,
    LightMode.SCREEN to LumaIcons.Screen,
    LightMode.PRESET to LumaIcons.AutoAwesome,
    LightMode.CUSTOM_COLOR to LumaIcons.Palette,
    LightMode.CUSTOM_IMAGE to LumaIcons.Image,
    LightMode.OFF to LumaIcons.Power
)
