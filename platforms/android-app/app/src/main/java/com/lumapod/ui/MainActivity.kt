// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.ui

import android.Manifest
import android.annotation.SuppressLint
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.media.AudioManager
import android.net.Uri
import android.os.Build
import android.os.Bundle
import android.provider.OpenableColumns
import android.provider.Settings
import android.view.KeyEvent
import androidx.activity.ComponentActivity
import androidx.activity.OnBackPressedCallback
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.res.stringResource
import androidx.core.content.ContextCompat
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.lifecycleScope
import com.lumapod.LumaApplication
import com.lumapod.R
import com.lumapod.i18n.LumaLocale
import com.lumapod.media.LumaNotificationListener
import com.lumapod.model.BackendMode
import com.lumapod.model.LumaUiState
import com.lumapod.service.LumaServiceHost
import com.lumapod.service.StutterNotifier
import com.lumapod.ui.components.ConnectionPermissionDialog
import com.lumapod.ui.screens.LumaAppShell
import com.lumapod.ui.screens.LumaDestination
import com.lumapod.ui.theme.LumaPodTheme
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch

class MainActivity : ComponentActivity() {

    companion object {
        const val EXTRA_INITIAL_TAB = "com.lumapod.extra.INITIAL_TAB"
        const val TAB_AUDIO = "audio"
    }

    private var requestedDestination by mutableStateOf<LumaDestination?>(null)

    private val notificationPermLauncher = registerForActivityResult(
        ActivityResultContracts.RequestPermission()
    ) { /* optional notification permission */ }

    private val pickImageLauncher = registerForActivityResult(
        ActivityResultContracts.GetContent()
    ) { uri: Uri? ->
        if (uri != null) {
            importPickedImage(uri)
        }
    }

    override fun attachBaseContext(newBase: Context) {
        super.attachBaseContext(LumaLocale.wrap(newBase))
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        enableEdgeToEdge()
        super.onCreate(savedInstanceState)
        volumeControlStream = AudioManager.STREAM_MUSIC

        LumaServiceHost.ensureStarted(this)
        applyNavigationIntent(intent)

        onBackPressedDispatcher.addCallback(this, object : OnBackPressedCallback(true) {
            override fun handleOnBackPressed() {
                val state = LumaServiceHost.uiState.value
                if (state.backendMode == BackendMode.EMBEDDED &&
                    (state.snapshot.connected || state.snapshot.busy || state.audioCaptureActive)
                ) {
                    moveTaskToBack(true)
                } else {
                    isEnabled = false
                    onBackPressedDispatcher.onBackPressed()
                }
            }
        })

        val isTv = StutterNotifier.isTvDevice(this)

        setContent {
            val uiState by LumaServiceHost.uiState.collectAsStateWithLifecycle()
            LaunchedEffect(uiState.backendMode) {
                if (uiState.backendMode == BackendMode.EMBEDDED ||
                    (uiState.backendMode == BackendMode.MAGISK && !isTv)
                ) {
                    requestNotificationPermissionIfNeeded()
                }
            }
            var connectingTo by rememberSaveable { mutableStateOf<String?>(null) }
            LumaPodTheme(
                themeMode = uiState.themeMode,
                dynamicColor = uiState.dynamicColor,
                isTv = isTv
            ) {
                LumaAppShell(
                    uiState = uiState,
                    messages = LumaServiceHost.messages,
                    requestedDestination = requestedDestination,
                    onRequestedDestinationHandled = { requestedDestination = null },
                    onConnect = { device ->
                        when (uiState.backendMode) {
                            BackendMode.EMBEDDED -> connectingTo = device.id
                            BackendMode.MAGISK -> LumaServiceHost.connectDirect(device.id)
                            BackendMode.DETECTING -> LumaServiceHost.emitMessage(getString(R.string.msg_detecting_service))
                        }
                    },
                    onDisconnect = { LumaServiceHost.disconnect() },
                    onRequestAudioCapture = {
                        startActivity(CaptureConsentActivity.forSession(this, uiState.snapshot.activeDeviceId))
                    },
                    onRefresh = {
                        LumaServiceHost.refresh()
                        LumaServiceHost.emitMessage(getString(R.string.msg_scanning_lan))
                    },
                    onAddManualDevice = { host, port, name, password ->
                        LumaServiceHost.addManualDevice(host, name, port, password)
                    },
                    onRemoveManualDevice = { LumaServiceHost.removeManualDevice(it) },
                    onVolumeChange = { LumaServiceHost.setVolume(it) },
                    onSetLatency = { mode, ms -> LumaServiceHost.setLatency(mode, ms) },
                    onSubmitPin = { LumaServiceHost.submitPin(it) },
                    onSubmitPassword = { devId, targetId, pwd ->
                        LumaServiceHost.submitPassword(devId, targetId, pwd)
                    },
                    onCancelPairing = { LumaServiceHost.cancelPairing() },
                    onSelectLightMode = { LumaServiceHost.setLightMode(it) },
                    onSelectPreset = { LumaServiceHost.selectPreset(it.id) },
                    onApplyCustomColors = { LumaServiceHost.setCustomColors(it) },
                    onPickCustomImage = {
                        try {
                            pickImageLauncher.launch("image/*")
                        } catch (_: Throwable) {
                            LumaServiceHost.emitMessage(getString(R.string.msg_no_image_picker))
                        }
                    },
                    onToggleAutoConnect = { LumaServiceHost.setAutoConnectLast(it) },
                    onToggleStutterNotify = { LumaServiceHost.setStutterNotify(it) },
                    onToggleVolumeKeyHijack = { LumaServiceHost.setVolumeKeyHijack(this, it) },
                    onArmVolumeKeyHijack = { LumaServiceHost.armVolumeKeyHijackOnGrant(it) },
                    onOpenAccessibilitySettings = { openAccessibilitySettings { startActivity(it) } },
                    onOpenAppDetailsSettings = ::openAppDetailsSettings,
                    onOpenNotificationAccess = { openNotificationListenerSettings { startActivity(it) } },
                    onOpenBootPopupSettings = { openBootPopupSettings { startActivity(it) } },
                    onOpenBatterySettings = ::openBatterySettings,
                    onSelectThemeMode = { LumaServiceHost.setThemeMode(this, it) },
                    onToggleDynamicColor = { LumaServiceHost.setDynamicColor(this, it) },
                    onSelectAppLanguage = { lang ->
                        if (LumaServiceHost.setAppLanguage(this, lang)) {
                            recreate()
                        }
                    },
                    onReadLogs = { LumaServiceHost.readLogs() },
                    onExitService = {
                        LumaServiceHost.stopServiceCompletely(this)
                        finish()
                    }
                )
                connectingTo?.let { id ->
                    ConnectionPermissions(uiState) {
                        connectingTo = null
                        connectEmbedded(id)
                    }
                }
            }
        }
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        setIntent(intent)
        applyNavigationIntent(intent)
    }

    private fun applyNavigationIntent(intent: Intent?) {
        if (intent?.getStringExtra(EXTRA_INITIAL_TAB) == TAB_AUDIO) {
            requestedDestination = LumaDestination.AUDIO
            intent.removeExtra(EXTRA_INITIAL_TAB)
        }
    }

    override fun onResume() {
        super.onResume()
        LumaServiceHost.onActivityResumed(this)
        LumaServiceHost.refreshPermissionStatus(this)
    }

    override fun onPause() {
        LumaServiceHost.onActivityPaused()
        super.onPause()
    }

    override fun onKeyDown(keyCode: Int, event: KeyEvent?): Boolean {
        val state = LumaServiceHost.uiState.value
        val snap = state.snapshot
        // In Magisk mode with active system volume link, let Android adjust STREAM_MUSIC
        // natively so SystemLink syncs hardware/remote volume keys smoothly to HomePod.
        if (state.backendMode == BackendMode.MAGISK && state.magiskVolumeLinked) {
            return super.onKeyDown(keyCode, event)
        }
        // In non-root mode, only hijack hardware volume keys when the user enabled the switch.
        if (state.backendMode == BackendMode.EMBEDDED && !state.volumeKeyHijackEnabled) {
            return super.onKeyDown(keyCode, event)
        }
        if (snap.connected) {
            when (keyCode) {
                KeyEvent.KEYCODE_VOLUME_UP -> {
                    val next = (snap.activeVolume + 4.0).coerceIn(0.0, 100.0)
                    LumaServiceHost.setVolume(next)
                    return true
                }
                KeyEvent.KEYCODE_VOLUME_DOWN -> {
                    val next = (snap.activeVolume - 4.0).coerceIn(0.0, 100.0)
                    LumaServiceHost.setVolume(next)
                    return true
                }
            }
        }
        return super.onKeyDown(keyCode, event)
    }

    // Keep the chosen speaker while the user visits Settings, even if they decline access.
    @Composable
    private fun ConnectionPermissions(ui: LumaUiState, onReady: () -> Unit) {
        val prefs = getSharedPreferences(LumaApplication.PREFS_UI, MODE_PRIVATE)
        var remaining by remember {
            mutableStateOf(ConnectionPermission.entries.filterNot { prefs.getBoolean(it.preference, false) })
        }
        var waitingFor by rememberSaveable { mutableStateOf<ConnectionPermission?>(null) }
        val settings = rememberLauncherForActivityResult(ActivityResultContracts.StartActivityForResult()) {
            // Settings doesn't return a grant result. Only enable volume control if
            // the user confirmed this prompt and actually enabled our service.
            LumaServiceHost.refreshPermissionStatus(this)
            if (waitingFor == ConnectionPermission.VOLUME && LumaServiceHost.uiState.value.volumeKeyServiceEnabled) {
                LumaServiceHost.setVolumeKeyHijack(this, true)
            }
            waitingFor = null
        }
        if (waitingFor != null || !ui.engineReady || ui.backendMode != BackendMode.EMBEDDED) return
        val prompt = remaining.firstOrNull {
            it.needsPrompt(ui) {
                Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q && !Settings.canDrawOverlays(this)
            }
        }
        if (prompt == null) {
            LaunchedEffect(Unit) { onReady() }
            return
        }
        key(prompt) {
            ConnectionPermissionDialog(
                title = stringResource(prompt.titleRes),
                message = stringResource(prompt.messageRes)
            ) { confirmed ->
                remaining = remaining - prompt
                if (confirmed) {
                    val launch: (Intent) -> Unit = { settings.launch(it) }
                    val opened = when (prompt) {
                        ConnectionPermission.ALBUM -> openNotificationListenerSettings(launch)
                        ConnectionPermission.VOLUME -> openAccessibilitySettings(launch)
                        ConnectionPermission.BOOT_POPUP -> openBootPopupSettings(launch)
                    }
                    if (opened) waitingFor = prompt
                }
                // If the system page was unavailable, allow a retry on a later connection.
                if (!confirmed || waitingFor != null) {
                    prefs.edit().putBoolean(prompt.preference, true).apply()
                }
            }
        }
    }

    private fun connectEmbedded(deviceId: String) {
        val ui = LumaServiceHost.uiState.value
        if (ui.backendMode != BackendMode.EMBEDDED) return
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.Q) {
            LumaServiceHost.emitMessage(getString(R.string.msg_android9_light_only))
            LumaServiceHost.connectDirect(deviceId)
        } else if (ui.hasMediaProjection && ui.audioCaptureActive) {
            LumaServiceHost.connectDirect(deviceId)
        } else {
            startActivity(CaptureConsentActivity.forConnection(this, deviceId))
        }
    }

    private fun importPickedImage(uri: Uri) {
        lifecycleScope.launch(Dispatchers.IO) {
            try {
                val bytes = contentResolver.openInputStream(uri)?.use { it.readBytes() }
                if (bytes == null || bytes.isEmpty()) {
                    LumaServiceHost.emitMessage(getString(R.string.msg_image_read_failed))
                    return@launch
                }
                if (bytes.size > 10 * 1024 * 1024) {
                    LumaServiceHost.emitMessage(getString(R.string.msg_image_too_large))
                    return@launch
                }
                val fileName = resolveDisplayName(uri) ?: getString(R.string.msg_default_image_name)
                LumaServiceHost.importCustomImage(fileName, bytes)
            } catch (t: Throwable) {
                LumaServiceHost.emitMessage(
                    getString(R.string.msg_image_import_failed, t.message ?: t.javaClass.simpleName)
                )
            }
        }
    }

    private fun resolveDisplayName(uri: Uri): String? {
        return try {
            contentResolver.query(uri, arrayOf(OpenableColumns.DISPLAY_NAME), null, null, null)?.use { c ->
                if (c.moveToFirst()) c.getString(0) else null
            }
        } catch (_: Throwable) {
            null
        }
    }

    private fun requestNotificationPermissionIfNeeded() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            val granted = ContextCompat.checkSelfPermission(
                this,
                Manifest.permission.POST_NOTIFICATIONS
            ) == PackageManager.PERMISSION_GRANTED
            if (!granted) {
                notificationPermLauncher.launch(Manifest.permission.POST_NOTIFICATIONS)
            }
        }
    }

    private fun openNotificationListenerSettings(launch: (Intent) -> Unit): Boolean {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
            val component = ComponentName(this, LumaNotificationListener::class.java)
            try {
                launch(Intent(Settings.ACTION_NOTIFICATION_LISTENER_DETAIL_SETTINGS).putExtra(
                    Settings.EXTRA_NOTIFICATION_LISTENER_COMPONENT_NAME, component.flattenToString()
                ))
                return true
            } catch (_: RuntimeException) {
                // Some OEMs only expose the list of notification listeners.
            }
        }
        return try {
            launch(Intent(Settings.ACTION_NOTIFICATION_LISTENER_SETTINGS))
            true
        } catch (_: RuntimeException) {
            LumaServiceHost.emitMessage(getString(R.string.msg_no_notif_listener_settings))
            false
        }
    }

    private fun openBootPopupSettings(launch: (Intent) -> Unit): Boolean {
        return try {
            launch(Intent(Settings.ACTION_MANAGE_OVERLAY_PERMISSION, Uri.fromParts("package", packageName, null)))
            true
        } catch (_: RuntimeException) {
            LumaServiceHost.emitMessage(getString(R.string.msg_allow_overlay_manual))
            false
        }
    }

    private fun openAccessibilitySettings(launch: (Intent) -> Unit): Boolean {
        return try {
            launch(Intent(Settings.ACTION_ACCESSIBILITY_SETTINGS))
            true
        } catch (_: RuntimeException) {
            LumaServiceHost.emitMessage(getString(R.string.msg_no_accessibility_settings))
            false
        }
    }

    private fun openAppDetailsSettings() {
        try {
            startActivity(
                Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS).setData(
                    Uri.fromParts("package", packageName, null)
                )
            )
        } catch (_: Throwable) {
            LumaServiceHost.emitMessage(getString(R.string.msg_open_app_details_failed))
        }
    }

    @SuppressLint("BatteryLife")
    private fun openBatterySettings() {
        val intent = Intent(Settings.ACTION_IGNORE_BATTERY_OPTIMIZATION_SETTINGS)
        try {
            startActivity(intent)
        } catch (_: Throwable) {
            try {
                startActivity(
                    Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS).setData(
                        Uri.fromParts("package", packageName, null)
                    )
                )
            } catch (_: Throwable) {
                LumaServiceHost.emitMessage(getString(R.string.msg_open_battery_failed))
            }
        }
    }
}
