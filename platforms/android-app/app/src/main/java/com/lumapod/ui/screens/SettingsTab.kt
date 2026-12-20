// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.ui.screens

import android.os.Build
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
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ExitToApp
import androidx.compose.material.icons.rounded.Notifications
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.FilterChip
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import com.lumapod.R
import com.lumapod.model.BackendMode
import com.lumapod.model.LumaUiState
import com.lumapod.model.ThemeMode
import com.lumapod.ui.components.LumaIcons
import com.lumapod.ui.theme.tvFocusRing

@OptIn(ExperimentalLayoutApi::class)
@Composable
fun SettingsTab(
    uiState: LumaUiState,
    onToggleAutoConnect: (Boolean) -> Unit,
    onToggleStutterNotify: (Boolean) -> Unit,
    onToggleVolumeKeyHijack: (Boolean) -> Unit,
    onOpenNotificationAccess: () -> Unit,
    onOpenBootPopupSettings: () -> Unit,
    onOpenBatterySettings: () -> Unit,
    onSelectThemeMode: (ThemeMode) -> Unit,
    onToggleDynamicColor: (Boolean) -> Unit,
    onOpenLanguagePicker: () -> Unit,
    onOpenRunModeGuide: () -> Unit,
    onOpenSoundGlowGuide: () -> Unit,
    onOpenDiagnostics: () -> Unit,
    onExitService: () -> Unit,
    onOpenAbout: () -> Unit,
    modifier: Modifier = Modifier
) {
    val snap = uiState.snapshot
    val isMagisk = uiState.backendMode == BackendMode.MAGISK

    LazyColumn(
        modifier = modifier.fillMaxSize(),
        contentPadding = PaddingValues(horizontal = 20.dp, vertical = 16.dp),
        verticalArrangement = Arrangement.spacedBy(16.dp)
    ) {
        // Section 1: Connection
        item(key = "sec_conn") {
            SettingsGroup(title = stringResource(R.string.settings_group_conn)) {
                val forwardedSec = uiState.pcmFrames / 48000
                SettingsActionRow(
                    icon = LumaIcons.GraphicEq,
                    title = stringResource(R.string.settings_run_mode_title),
                    subtitle = when {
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
                    },
                    badge = stringResource(
                        when {
                            isMagisk && uiState.audioCaptureActive -> R.string.settings_badge_forwarding
                            isMagisk -> R.string.settings_badge_system_service
                            uiState.audioCaptureActive -> R.string.settings_badge_capturing
                            else -> R.string.settings_badge_ready
                        }
                    ),
                    badgeHighlight = isMagisk,
                    onClick = onOpenRunModeGuide
                )
                if (!isMagisk) {
                    val hijackActive = uiState.volumeKeyHijackEnabled && uiState.volumeKeyServiceEnabled
                    HorizontalDivider(modifier = Modifier.padding(horizontal = 12.dp))
                    SettingsSwitchRow(
                        icon = LumaIcons.VolumeUp,
                        title = stringResource(R.string.settings_vol_hijack_title),
                        subtitle = stringResource(
                            if (hijackActive) R.string.settings_vol_hijack_on
                            else R.string.settings_vol_hijack_off
                        ),
                        checked = hijackActive,
                        onCheckedChange = onToggleVolumeKeyHijack
                    )
                }
                HorizontalDivider(modifier = Modifier.padding(horizontal = 12.dp))
                SettingsSwitchRow(
                    icon = LumaIcons.Link,
                    title = stringResource(
                        if (isMagisk) R.string.settings_autoconnect_title_magisk
                        else R.string.settings_autoconnect_title_embedded
                    ),
                    subtitle = stringResource(
                        when {
                            isMagisk -> R.string.settings_autoconnect_sub_magisk
                            Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q -> R.string.settings_autoconnect_sub_embedded_q
                            else -> R.string.settings_autoconnect_sub_embedded
                        }
                    ),
                    checked = snap.autoConnectLast,
                    enabled = uiState.engineReady,
                    onCheckedChange = onToggleAutoConnect
                )
                HorizontalDivider(modifier = Modifier.padding(horizontal = 12.dp))
                SettingsSwitchRow(
                    icon = Icons.Rounded.Notifications,
                    title = stringResource(R.string.settings_stutter_notify_title),
                    subtitle = stringResource(R.string.settings_stutter_notify_sub),
                    checked = snap.stutterNotify,
                    enabled = uiState.engineReady,
                    onCheckedChange = onToggleStutterNotify
                )
            }
        }

        // Section 2: Permissions
        item(key = "sec_perm") {
            SettingsGroup(title = stringResource(R.string.settings_group_perm)) {
                SettingsActionRow(
                    icon = Icons.Rounded.Notifications,
                    title = stringResource(R.string.settings_notif_access_title),
                    subtitle = stringResource(R.string.settings_notif_access_sub),
                    badge = stringResource(
                        if (uiState.notificationAccessGranted) R.string.settings_badge_granted
                        else R.string.settings_badge_enable
                    ),
                    badgeHighlight = !uiState.notificationAccessGranted,
                    onClick = onOpenNotificationAccess
                )
                if (!isMagisk) {
                    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q && snap.autoConnectLast) {
                        HorizontalDivider(modifier = Modifier.padding(horizontal = 12.dp))
                        SettingsActionRow(
                            icon = Icons.Rounded.Notifications,
                            title = stringResource(R.string.settings_boot_popup_title),
                            subtitle = stringResource(R.string.settings_boot_popup_sub),
                            badge = stringResource(R.string.settings_badge_sys_settings),
                            onClick = onOpenBootPopupSettings
                        )
                    }
                    HorizontalDivider(modifier = Modifier.padding(horizontal = 12.dp))
                    SettingsActionRow(
                        icon = LumaIcons.Battery,
                        title = stringResource(R.string.settings_battery_title),
                        subtitle = stringResource(R.string.settings_battery_sub),
                        onClick = onOpenBatterySettings
                    )
                }
            }
        }

        // Section 3: Material Design 3 Language & Appearance
        item(key = "sec_theme") {
            SettingsGroup(title = stringResource(R.string.settings_group_appearance)) {
                val currentLangLabel = uiState.appLanguage.nativeLabel
                    ?: stringResource(R.string.language_system)
                SettingsActionRow(
                    icon = LumaIcons.Language,
                    title = stringResource(R.string.language_title),
                    subtitle = currentLangLabel,
                    onClick = onOpenLanguagePicker
                )
                HorizontalDivider(modifier = Modifier.padding(horizontal = 12.dp))
                Column(
                    modifier = Modifier
                        .fillMaxWidth()
                        .padding(horizontal = 12.dp, vertical = 12.dp),
                    verticalArrangement = Arrangement.spacedBy(10.dp)
                ) {
                    Row(
                        verticalAlignment = Alignment.CenterVertically,
                        horizontalArrangement = Arrangement.spacedBy(12.dp)
                    ) {
                        Icon(
                            imageVector = LumaIcons.Palette,
                            contentDescription = null,
                            tint = MaterialTheme.colorScheme.primary
                        )
                        Text(stringResource(R.string.settings_theme_title), style = MaterialTheme.typography.titleSmall)
                    }
                    FlowRow(
                        horizontalArrangement = Arrangement.spacedBy(8.dp),
                        verticalArrangement = Arrangement.spacedBy(6.dp)
                    ) {
                        ThemeMode.entries.forEach { mode ->
                            FilterChip(
                                selected = uiState.themeMode == mode,
                                onClick = { onSelectThemeMode(mode) },
                                label = { Text(stringResource(mode.labelRes)) },
                                modifier = Modifier.tvFocusRing(
                                    shape = RoundedCornerShape(10.dp),
                                    scaleOnFocus = 1f
                                )
                            )
                        }
                    }
                }
                if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
                    HorizontalDivider(modifier = Modifier.padding(horizontal = 12.dp))
                    SettingsSwitchRow(
                        icon = LumaIcons.Palette,
                        title = stringResource(R.string.settings_dynamic_color_title),
                        subtitle = stringResource(R.string.settings_dynamic_color_sub),
                        checked = uiState.dynamicColor,
                        onCheckedChange = onToggleDynamicColor
                    )
                }
            }
        }

        // Section 4: Help & Diagnostics
        item(key = "sec_help") {
            SettingsGroup(title = stringResource(R.string.settings_group_help)) {
                SettingsActionRow(
                    icon = LumaIcons.Help,
                    title = stringResource(R.string.settings_guide_title),
                    subtitle = stringResource(R.string.settings_guide_sub),
                    onClick = onOpenSoundGlowGuide
                )
                HorizontalDivider(modifier = Modifier.padding(horizontal = 12.dp))
                SettingsActionRow(
                    icon = LumaIcons.Description,
                    title = stringResource(R.string.settings_logs_title),
                    subtitle = stringResource(R.string.settings_logs_sub),
                    onClick = onOpenDiagnostics
                )
                HorizontalDivider(modifier = Modifier.padding(horizontal = 12.dp))
                SettingsActionRow(
                    icon = LumaIcons.Info,
                    title = stringResource(R.string.settings_about_title),
                    subtitle = stringResource(R.string.settings_about_sub),
                    onClick = onOpenAbout
                )
                HorizontalDivider(modifier = Modifier.padding(horizontal = 12.dp))
                SettingsActionRow(
                    icon = Icons.AutoMirrored.Rounded.ExitToApp,
                    title = stringResource(
                        if (isMagisk) R.string.settings_exit_title_magisk
                        else R.string.settings_exit_title_embedded
                    ),
                    subtitle = stringResource(
                        if (isMagisk) R.string.settings_exit_sub_magisk
                        else R.string.settings_exit_sub_embedded
                    ),
                    onClick = onExitService
                )
            }
        }

        item { Spacer(Modifier.height(12.dp)) }
    }
}

@Composable
internal fun SettingsGroup(
    title: String,
    content: @Composable () -> Unit
) {
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(
            text = title,
            style = MaterialTheme.typography.labelLarge,
            color = MaterialTheme.colorScheme.primary,
            modifier = Modifier.padding(horizontal = 6.dp)
        )
        Card(
            shape = RoundedCornerShape(22.dp),
            colors = CardDefaults.cardColors(
                containerColor = MaterialTheme.colorScheme.surfaceContainerLow
            ),
            modifier = Modifier.fillMaxWidth()
        ) {
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(4.dp)
            ) {
                content()
            }
        }
    }
}

@Composable
private fun SettingsSwitchRow(
    icon: ImageVector,
    title: String,
    subtitle: String,
    checked: Boolean,
    enabled: Boolean = true,
    onCheckedChange: (Boolean) -> Unit
) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .tvFocusRing(
                shape = RoundedCornerShape(18.dp),
                scaleOnFocus = 1f,
                focusedTintAlpha = 0.08f
            )
            .clip(RoundedCornerShape(18.dp))
            .clickable(enabled = enabled) { onCheckedChange(!checked) }
            .padding(horizontal = 12.dp, vertical = 14.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        Icon(
            imageVector = icon,
            contentDescription = null,
            tint = MaterialTheme.colorScheme.primary,
            modifier = Modifier.size(22.dp)
        )
        Spacer(Modifier.width(14.dp))
        Column(modifier = Modifier.weight(1f)) {
            Text(title, style = MaterialTheme.typography.titleSmall)
            Spacer(Modifier.height(2.dp))
            Text(
                text = subtitle,
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant
            )
        }
        Spacer(Modifier.width(12.dp))
        Switch(
            checked = checked,
            enabled = enabled,
            onCheckedChange = null // handled by full row click for effortless TV remote & touch UX
        )
    }
}

@Composable
private fun SettingsActionRow(
    icon: ImageVector,
    title: String,
    subtitle: String,
    badge: String? = null,
    badgeHighlight: Boolean = false,
    onClick: () -> Unit
) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .tvFocusRing(
                shape = RoundedCornerShape(18.dp),
                scaleOnFocus = 1f,
                focusedTintAlpha = 0.08f
            )
            .clip(RoundedCornerShape(18.dp))
            .clickable(onClick = onClick)
            .padding(horizontal = 12.dp, vertical = 14.dp),
        verticalAlignment = Alignment.CenterVertically
    ) {
        Icon(
            imageVector = icon,
            contentDescription = null,
            tint = MaterialTheme.colorScheme.primary,
            modifier = Modifier.size(22.dp)
        )
        Spacer(Modifier.width(14.dp))
        Column(modifier = Modifier.weight(1f)) {
            Text(title, style = MaterialTheme.typography.titleSmall)
            Spacer(Modifier.height(2.dp))
            Text(
                text = subtitle,
                style = MaterialTheme.typography.bodySmall,
                color = MaterialTheme.colorScheme.onSurfaceVariant
            )
        }
        if (badge != null) {
            Spacer(Modifier.width(10.dp))
            Surface(
                shape = RoundedCornerShape(10.dp),
                color = if (badgeHighlight) MaterialTheme.colorScheme.primaryContainer
                else MaterialTheme.colorScheme.surfaceContainerHighest
            ) {
                Text(
                    text = badge,
                    style = MaterialTheme.typography.labelMedium,
                    color = if (badgeHighlight) MaterialTheme.colorScheme.onPrimaryContainer
                    else MaterialTheme.colorScheme.onSurfaceVariant,
                    modifier = Modifier.padding(horizontal = 10.dp, vertical = 4.dp)
                )
            }
        }
        Spacer(Modifier.width(4.dp))
        Icon(
            imageVector = LumaIcons.ChevronRight,
            contentDescription = null,
            tint = MaterialTheme.colorScheme.onSurfaceVariant
        )
    }
}
