// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.ui.screens

import androidx.annotation.StringRes
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Settings
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilledTonalButton
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.NavigationBar
import androidx.compose.material3.NavigationBarItem
import androidx.compose.material3.NavigationRail
import androidx.compose.material3.NavigationRailItem
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.TopAppBarDefaults
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import com.lumapod.R
import com.lumapod.i18n.AppLanguage
import com.lumapod.model.DeviceView
import com.lumapod.model.LightMode
import com.lumapod.model.LumaUiState
import com.lumapod.model.Preset
import com.lumapod.model.ThemeMode
import com.lumapod.ui.components.AddManualDeviceDialog
import com.lumapod.ui.components.CustomColorsDialog
import com.lumapod.ui.components.DiagnosticsLogDialog
import com.lumapod.ui.components.HomePodHeroCard
import com.lumapod.ui.components.LanguagePickerDialog
import com.lumapod.ui.components.LumaIcons
import com.lumapod.ui.components.PairingDialog
import com.lumapod.ui.components.RemoveDeviceDialog
import com.lumapod.ui.components.RunModeGuideDialog
import com.lumapod.ui.components.SoundGlowGuideDialog
import com.lumapod.ui.components.VolumeKeyPermissionDialog
import com.lumapod.ui.theme.LocalIsTvMode
import com.lumapod.ui.theme.tvFocusRing
import kotlinx.coroutines.flow.SharedFlow

enum class LumaDestination(@StringRes val labelRes: Int, val icon: ImageVector) {
    DEVICES(R.string.nav_devices, LumaIcons.Speaker),
    AUDIO(R.string.nav_audio, LumaIcons.GraphicEq),
    GLOW(R.string.nav_glow, LumaIcons.AutoAwesome),
    SETTINGS(R.string.nav_settings, Icons.Rounded.Settings)
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun LumaAppShell(
    uiState: LumaUiState,
    messages: SharedFlow<String>,
    requestedDestination: LumaDestination? = null,
    onRequestedDestinationHandled: () -> Unit = {},
    onConnect: (DeviceView) -> Unit,
    onDisconnect: () -> Unit,
    onRequestAudioCapture: () -> Unit,
    onRefresh: () -> Unit,
    onAddManualDevice: (host: String, port: Int, name: String, password: String) -> Unit,
    onRemoveManualDevice: (String) -> Unit,
    onVolumeChange: (Double) -> Unit,
    onSetLatency: (mode: String, latencyMs: Int) -> Unit,
    onSubmitPin: (String) -> Unit,
    onSubmitPassword: (deviceId: String, targetId: String, password: String) -> Unit,
    onCancelPairing: () -> Unit,
    onSelectLightMode: (LightMode) -> Unit,
    onSelectPreset: (Preset) -> Unit,
    onApplyCustomColors: (List<String>) -> Unit,
    onPickCustomImage: () -> Unit,
    onToggleAutoConnect: (Boolean) -> Unit,
    onToggleStutterNotify: (Boolean) -> Unit,
    onToggleVolumeKeyHijack: (Boolean) -> Unit,
    onArmVolumeKeyHijack: (Boolean) -> Unit,
    onOpenAccessibilitySettings: () -> Unit,
    onOpenAppDetailsSettings: () -> Unit,
    onOpenNotificationAccess: () -> Unit,
    onOpenBootPopupSettings: () -> Unit,
    onOpenBatterySettings: () -> Unit,
    onSelectThemeMode: (ThemeMode) -> Unit,
    onToggleDynamicColor: (Boolean) -> Unit,
    onSelectAppLanguage: (AppLanguage) -> Unit,
    onReadLogs: () -> Unit,
    onExitService: () -> Unit
) {
    val isTv = LocalIsTvMode.current
    var destination by rememberSaveable { mutableStateOf(LumaDestination.DEVICES) }
    var showAddManual by remember { mutableStateOf(false) }
    var pendingRemoveDevice by remember { mutableStateOf<DeviceView?>(null) }
    var showCustomColors by remember { mutableStateOf(false) }
    var showRunModeGuide by remember { mutableStateOf(false) }
    var showGuide by remember { mutableStateOf(false) }
    var showVolumeKeyPermDialog by remember { mutableStateOf(false) }
    var showLanguagePicker by remember { mutableStateOf(false) }
    var showLogs by remember { mutableStateOf(false) }
    var showAbout by rememberSaveable { mutableStateOf(false) }
    val snackbarHostState = remember { SnackbarHostState() }

    LaunchedEffect(messages) {
        messages.collect { msg ->
            snackbarHostState.showSnackbar(msg)
        }
    }

    LaunchedEffect(requestedDestination) {
        if (requestedDestination != null) {
            showAbout = false
            destination = requestedDestination
            onRequestedDestinationHandled()
        }
    }

    if (showAbout) {
        AboutScreen(onBack = { showAbout = false })
        return
    }

    BoxWithConstraints(modifier = Modifier.fillMaxSize()) {
        val screenWidth = maxWidth
        val isWide = screenWidth >= 600.dp || isTv
        val presetColumns = when {
            screenWidth >= 960.dp -> 4
            screenWidth >= 600.dp -> 2
            else -> 2
        }

        if (!isWide) {
            // Compact Phone Layout: M3 TopAppBar + Bottom NavigationBar
            Scaffold(
                topBar = {
                    TopAppBar(
                        title = { BrandTitle() },
                        colors = TopAppBarDefaults.topAppBarColors(
                            containerColor = MaterialTheme.colorScheme.surface
                        )
                    )
                },
                bottomBar = {
                    NavigationBar {
                        LumaDestination.entries.forEach { dest ->
                            val label = stringResource(dest.labelRes)
                            NavigationBarItem(
                                selected = destination == dest,
                                onClick = { destination = dest },
                                icon = { Icon(dest.icon, contentDescription = label) },
                                label = { Text(label) }
                            )
                        }
                    }
                },
                snackbarHost = { SnackbarHost(snackbarHostState) }
            ) { innerPadding ->
                TabContent(
                    destination = destination,
                    uiState = uiState,
                    showInlineHero = true,
                    presetColumns = presetColumns,
                    onConnect = onConnect,
                    onDisconnect = onDisconnect,
                    onRequestAudioCapture = onRequestAudioCapture,
                    onRefresh = onRefresh,
                    onOpenAddManual = { showAddManual = true },
                    onRequestRemoveManual = { pendingRemoveDevice = it },
                    onVolumeChange = onVolumeChange,
                    onSetLatency = onSetLatency,
                    onSelectLightMode = onSelectLightMode,
                    onSelectPreset = onSelectPreset,
                    onOpenCustomColors = { showCustomColors = true },
                    onPickCustomImage = onPickCustomImage,
                    onToggleAutoConnect = onToggleAutoConnect,
                    onToggleStutterNotify = onToggleStutterNotify,
                    onToggleVolumeKeyHijack = { wantOn ->
                        if (wantOn && !uiState.volumeKeyServiceEnabled) {
                            onArmVolumeKeyHijack(true)
                            showVolumeKeyPermDialog = true
                        } else {
                            onToggleVolumeKeyHijack(wantOn)
                        }
                    },
                    onOpenNotificationAccess = onOpenNotificationAccess,
                    onOpenBootPopupSettings = onOpenBootPopupSettings,
                    onOpenBatterySettings = onOpenBatterySettings,
                    onSelectThemeMode = onSelectThemeMode,
                    onToggleDynamicColor = onToggleDynamicColor,
                    onOpenLanguagePicker = { showLanguagePicker = true },
                    onOpenRunModeGuide = { showRunModeGuide = true },
                    onOpenSoundGlowGuide = { showGuide = true },
                    onOpenDiagnostics = {
                        onReadLogs()
                        showLogs = true
                    },
                    onExitService = onExitService,
                    onOpenAbout = { showAbout = true },
                    modifier = Modifier.padding(innerPadding)
                )
            }
        } else {
            // Tablet / Landscape / Android TV Layout: M3 NavigationRail + Two-Pane Split
            Scaffold(
                snackbarHost = { SnackbarHost(snackbarHostState) }
            ) { innerPadding ->
                Column(
                    modifier = Modifier
                        .fillMaxSize()
                        .padding(innerPadding)
                ) {
                    Row(
                        modifier = Modifier
                            .weight(1f)
                            .fillMaxWidth()
                    ) {
                        NavigationRail(
                            modifier = Modifier
                                .fillMaxHeight()
                                .statusBarsPadding()
                                .padding(vertical = 12.dp)
                        ) {
                            LumaDestination.entries.forEach { dest ->
                                val label = stringResource(dest.labelRes)
                                NavigationRailItem(
                                    selected = destination == dest,
                                    onClick = { destination = dest },
                                    icon = { Icon(dest.icon, contentDescription = label) },
                                    label = { Text(label) },
                                    modifier = Modifier
                                        .padding(horizontal = 4.dp, vertical = 4.dp)
                                        .tvFocusRing(
                                            shape = RoundedCornerShape(14.dp),
                                            scaleOnFocus = 1f,
                                            focusedTintAlpha = 0.08f
                                        )
                                )
                            }
                        }

                        // Persistent Left Pane: Brand + Live HomePod Hero + Quick Light Power Toggle
                        Column(
                            modifier = Modifier
                                .width(if (screenWidth >= 960.dp) 360.dp else 300.dp)
                                .fillMaxHeight()
                                .verticalScroll(rememberScrollState())
                                .padding(start = 12.dp, end = 8.dp, top = 16.dp, bottom = 16.dp),
                            verticalArrangement = Arrangement.spacedBy(14.dp)
                        ) {
                            BrandTitle(modifier = Modifier.padding(horizontal = 6.dp))
                            HomePodHeroCard(
                                uiState = uiState,
                                compact = false,
                                modifier = Modifier.fillMaxWidth()
                            )
                            val snap = uiState.snapshot
                            FilledTonalButton(
                                onClick = {
                                    if (snap.isLit) {
                                        onSelectLightMode(LightMode.OFF)
                                    } else {
                                        onSelectLightMode(if (snap.screenBeforeOff) LightMode.SCREEN else LightMode.PRESET)
                                    }
                                },
                                modifier = Modifier
                                    .fillMaxWidth()
                                    .tvFocusRing(CircleShape, scaleOnFocus = 1f)
                            ) {
                                Icon(
                                    imageVector = if (snap.isLit) LumaIcons.Power else LumaIcons.Lightbulb,
                                    contentDescription = null,
                                    modifier = Modifier.size(18.dp)
                                )
                                Spacer(Modifier.width(8.dp))
                                Text(
                                    stringResource(
                                        if (snap.isLit) R.string.shell_light_turn_off
                                        else R.string.shell_light_turn_on
                                    )
                                )
                            }
                        }

                        // Right Pane: Active Destination Content
                        TabContent(
                            destination = destination,
                            uiState = uiState,
                            showInlineHero = false,
                            presetColumns = presetColumns,
                            onConnect = onConnect,
                            onDisconnect = onDisconnect,
                            onRequestAudioCapture = onRequestAudioCapture,
                            onRefresh = onRefresh,
                            onOpenAddManual = { showAddManual = true },
                            onRequestRemoveManual = { pendingRemoveDevice = it },
                            onVolumeChange = onVolumeChange,
                            onSetLatency = onSetLatency,
                            onSelectLightMode = onSelectLightMode,
                            onSelectPreset = onSelectPreset,
                            onOpenCustomColors = { showCustomColors = true },
                            onPickCustomImage = onPickCustomImage,
                            onToggleAutoConnect = onToggleAutoConnect,
                            onToggleStutterNotify = onToggleStutterNotify,
                            onToggleVolumeKeyHijack = { wantOn ->
                                if (wantOn && !uiState.volumeKeyServiceEnabled) {
                                    onArmVolumeKeyHijack(true)
                                    showVolumeKeyPermDialog = true
                                } else {
                                    onToggleVolumeKeyHijack(wantOn)
                                }
                            },
                            onOpenNotificationAccess = onOpenNotificationAccess,
                            onOpenBootPopupSettings = onOpenBootPopupSettings,
                            onOpenBatterySettings = onOpenBatterySettings,
                            onSelectThemeMode = onSelectThemeMode,
                            onToggleDynamicColor = onToggleDynamicColor,
                            onOpenLanguagePicker = { showLanguagePicker = true },
                            onOpenRunModeGuide = { showRunModeGuide = true },
                            onOpenSoundGlowGuide = { showGuide = true },
                            onOpenDiagnostics = {
                                onReadLogs()
                                showLogs = true
                            },
                            onExitService = onExitService,
                            onOpenAbout = { showAbout = true },
                            modifier = Modifier
                                .weight(1f)
                                .fillMaxHeight()
                        )
                    }

                    if (isTv) {
                        Surface(
                            color = MaterialTheme.colorScheme.surfaceContainerLow,
                            modifier = Modifier.fillMaxWidth()
                        ) {
                            Text(
                                text = stringResource(R.string.tv_remote_hint),
                                style = MaterialTheme.typography.labelMedium,
                                color = MaterialTheme.colorScheme.onSurfaceVariant,
                                textAlign = TextAlign.Center,
                                modifier = Modifier
                                    .fillMaxWidth()
                                    .padding(vertical = 8.dp)
                            )
                        }
                    }
                }
            }
        }
    }

    // Dialogs
    if (showAddManual) {
        AddManualDeviceDialog(
            onDismiss = { showAddManual = false },
            onAdd = { host, port, name, password ->
                showAddManual = false
                onAddManualDevice(host, port, name, password)
            }
        )
    }

    pendingRemoveDevice?.let { dev ->
        RemoveDeviceDialog(
            device = dev,
            onDismiss = { pendingRemoveDevice = null },
            onConfirm = {
                pendingRemoveDevice = null
                onRemoveManualDevice(dev.id)
            }
        )
    }

    if (showCustomColors) {
        CustomColorsDialog(
            initialColors = uiState.snapshot.colors,
            onDismiss = { showCustomColors = false },
            onApply = { colors ->
                showCustomColors = false
                onApplyCustomColors(colors)
            }
        )
    }

    if (showRunModeGuide) {
        RunModeGuideDialog(onDismiss = { showRunModeGuide = false })
    }

    if (showGuide) {
        SoundGlowGuideDialog(onDismiss = { showGuide = false })
    }

    if (showVolumeKeyPermDialog) {
        VolumeKeyPermissionDialog(
            onOpenAppDetails = {
                onArmVolumeKeyHijack(true)
                onOpenAppDetailsSettings()
            },
            onOpenAccessibility = {
                showVolumeKeyPermDialog = false
                onArmVolumeKeyHijack(true)
                onOpenAccessibilitySettings()
            },
            onDismiss = {
                showVolumeKeyPermDialog = false
                onArmVolumeKeyHijack(false)
            }
        )
    }

    if (showLanguagePicker) {
        LanguagePickerDialog(
            selectedLanguage = uiState.appLanguage,
            onSelect = { lang ->
                showLanguagePicker = false
                if (uiState.appLanguage != lang) {
                    onSelectAppLanguage(lang)
                }
            },
            onDismiss = { showLanguagePicker = false }
        )
    }

    if (showLogs) {
        DiagnosticsLogDialog(
            logs = uiState.diagnosticLogs,
            onRefresh = onReadLogs,
            onDismiss = { showLogs = false }
        )
    }

    uiState.snapshot.pairing?.let { prompt ->
        PairingDialog(
            prompt = prompt,
            onSubmitPin = onSubmitPin,
            onSubmitPassword = onSubmitPassword,
            onCancel = onCancelPairing
        )
    }
}

@Composable
private fun BrandTitle(modifier: Modifier = Modifier) {
    Text(
        text = "LumaPod",
        style = MaterialTheme.typography.titleLarge,
        fontWeight = FontWeight.Bold,
        modifier = modifier
    )
}

@Composable
private fun TabContent(
    destination: LumaDestination,
    uiState: LumaUiState,
    showInlineHero: Boolean,
    presetColumns: Int,
    onConnect: (DeviceView) -> Unit,
    onDisconnect: () -> Unit,
    onRequestAudioCapture: () -> Unit,
    onRefresh: () -> Unit,
    onOpenAddManual: () -> Unit,
    onRequestRemoveManual: (DeviceView) -> Unit,
    onVolumeChange: (Double) -> Unit,
    onSetLatency: (mode: String, latencyMs: Int) -> Unit,
    onSelectLightMode: (LightMode) -> Unit,
    onSelectPreset: (Preset) -> Unit,
    onOpenCustomColors: () -> Unit,
    onPickCustomImage: () -> Unit,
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
    when (destination) {
        LumaDestination.DEVICES -> DevicesTab(
            uiState = uiState,
            showInlineHero = showInlineHero,
            onConnect = onConnect,
            onDisconnect = onDisconnect,
            onRequestAudioCapture = onRequestAudioCapture,
            onRefresh = onRefresh,
            onOpenAddManual = onOpenAddManual,
            onRequestRemoveManual = onRequestRemoveManual,
            onVolumeChange = onVolumeChange,
            modifier = modifier
        )
        LumaDestination.AUDIO -> AudioTab(
            uiState = uiState,
            onSetLatency = onSetLatency,
            modifier = modifier
        )
        LumaDestination.GLOW -> GlowTab(
            uiState = uiState,
            showInlineHero = showInlineHero,
            presetColumns = presetColumns,
            onSelectMode = onSelectLightMode,
            onSelectPreset = onSelectPreset,
            onOpenCustomColors = onOpenCustomColors,
            onPickCustomImage = onPickCustomImage,
            onOpenNotificationAccess = onOpenNotificationAccess,
            modifier = modifier
        )
        LumaDestination.SETTINGS -> SettingsTab(
            uiState = uiState,
            onToggleAutoConnect = onToggleAutoConnect,
            onToggleStutterNotify = onToggleStutterNotify,
            onToggleVolumeKeyHijack = onToggleVolumeKeyHijack,
            onOpenNotificationAccess = onOpenNotificationAccess,
            onOpenBootPopupSettings = onOpenBootPopupSettings,
            onOpenBatterySettings = onOpenBatterySettings,
            onSelectThemeMode = onSelectThemeMode,
            onToggleDynamicColor = onToggleDynamicColor,
            onOpenLanguagePicker = onOpenLanguagePicker,
            onOpenRunModeGuide = onOpenRunModeGuide,
            onOpenSoundGlowGuide = onOpenSoundGlowGuide,
            onOpenDiagnostics = onOpenDiagnostics,
            onExitService = onExitService,
            onOpenAbout = onOpenAbout,
            modifier = modifier
        )
    }
}
