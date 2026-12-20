// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.service

import android.app.Notification
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.Service
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.content.IntentFilter
import android.content.pm.ServiceInfo
import android.media.AudioManager
import android.media.projection.MediaProjectionManager
import android.net.ConnectivityManager
import android.net.LinkProperties
import android.net.Network
import android.net.NetworkCapabilities
import android.net.NetworkRequest
import android.os.Build
import android.os.IBinder
import android.os.PowerManager
import android.os.SystemClock
import android.util.Log
import androidx.core.app.NotificationCompat
import androidx.core.app.ServiceCompat
import androidx.core.content.ContextCompat
import com.lumapod.LumaApplication
import com.lumapod.R
import com.lumapod.engine.GoEngineBridge
import com.lumapod.engine.MagiskDaemonBridge
import com.lumapod.engine.MagiskStateUpdate
import com.lumapod.engine.NsdDiscoveryHelper
import com.lumapod.i18n.AppLanguage
import com.lumapod.i18n.LumaLocale
import com.lumapod.media.AudioScreenCapturer
import com.lumapod.media.LocalSpeakerMuteGuard
import com.lumapod.media.LumaNotificationListener
import com.lumapod.media.LumaVolumeKeyService
import com.lumapod.model.BackendMode
import com.lumapod.model.EngineSnapshot
import com.lumapod.model.LightMode
import com.lumapod.model.LumaUiState
import com.lumapod.model.Preset
import com.lumapod.model.ThemeMode
import com.lumapod.ui.MainActivity
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.Job
import kotlinx.coroutines.MainScope
import kotlinx.coroutines.cancel
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharedFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asSharedFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.coroutines.withTimeoutOrNull
import java.io.File
import java.lang.ref.WeakReference
import java.util.concurrent.atomic.AtomicBoolean
import kotlin.concurrent.thread

/**
 * Shared state and command hub that automatically adapts between:
 *  - Magisk system daemon mode (`lumapodd` over `@local.lumapod.control`), and
 *  - Non-root embedded mode (`LumaForegroundService` + `liblumapod_engine.so`).
 */
object LumaServiceHost {
    private const val TAG = "LumaServiceHost"

    private val _uiState = MutableStateFlow(LumaUiState())
    val uiState: StateFlow<LumaUiState> = _uiState.asStateFlow()

    private val _messages = MutableSharedFlow<String>(extraBufferCapacity = 8)
    val messages: SharedFlow<String> = _messages.asSharedFlow()

    private enum class Startup { APP, BOOT, MAGISK_ONLY }

    private val embeddedStarting = AtomicBoolean(false)
    private val activityForeground = AtomicBoolean(false)
    private val pendingEnableVolumeKeyHijack = AtomicBoolean(false)

    @Volatile
    private var appContext: Context? = null

    @Volatile
    private var serviceRef: WeakReference<LumaForegroundService>? = null

    @Volatile
    private var magiskBridge: MagiskDaemonBridge? = null

    @Volatile
    private var magiskNsd: NsdDiscoveryHelper? = null

    private fun localizedString(resId: Int, vararg args: Any): String {
        val ctx = appContext ?: return ""
        return LumaLocale.localizedContext(ctx).getString(resId, *args)
    }

    private val magiskListener = object : MagiskDaemonBridge.Listener {
        override fun onMagiskState(update: MagiskStateUpdate) {
            applyMagiskUpdate(update)
        }

        override fun onMagiskDisconnected(consecutiveFailures: Int) {
            if (consecutiveFailures >= 3) {
                _uiState.update {
                    it.copy(
                        engineReady = false,
                        engineError = localizedString(R.string.msg_magisk_disconnected)
                    )
                }
            }
        }
    }

    internal fun attach(service: LumaForegroundService) {
        serviceRef = WeakReference(service)
        embeddedStarting.set(false)
        syncAppPreferences(service)
        _uiState.update { it.copy(backendMode = BackendMode.EMBEDDED) }
    }

    internal fun detach(service: LumaForegroundService) {
        if (serviceRef?.get() === service) {
            serviceRef = null
            embeddedStarting.set(false)
        }
    }

    internal fun updateState(transform: (LumaUiState) -> LumaUiState) {
        _uiState.update(transform)
    }

    internal fun emitMessage(message: String) {
        if (message.isNotBlank()) {
            _messages.tryEmit(message)
        }
    }

    private fun syncAppPreferences(context: Context) {
        val ctx = context.applicationContext
        appContext = ctx
        val app = ctx as? LumaApplication
        val serviceEnabled = LumaVolumeKeyService.isServiceEnabled(ctx)
        val savedHijack = app?.loadVolumeKeyHijack() ?: false
        _uiState.update {
            it.copy(
                themeMode = app?.loadThemeMode() ?: it.themeMode,
                dynamicColor = app?.loadDynamicColor() ?: it.dynamicColor,
                appLanguage = LumaLocale.loadAppLanguage(ctx),
                notificationAccessGranted = LumaNotificationListener.isPermissionGranted(ctx),
                volumeKeyHijackEnabled = savedHijack && serviceEnabled,
                volumeKeyServiceEnabled = serviceEnabled
            )
        }
    }

    fun ensureStarted(context: Context) {
        val ctx = context.applicationContext
        syncAppPreferences(ctx)

        if (magiskBridge != null) {
            magiskBridge?.setForegroundActive(activityForeground.get())
            if (activityForeground.get()) {
                startMagiskNsd(ctx)
            }
            return
        }
        serviceRef?.get()?.let {
            it.onAppOpened()
            return
        }
        if (embeddedStarting.get()) return

        _uiState.update { it.copy(backendMode = BackendMode.DETECTING, engineError = "") }
        thread(name = "lumapod-backend-probe", isDaemon = true) {
            detectBackend(ctx, Startup.APP)
        }
    }

    // Called on the receiver's worker thread while its PendingResult is held.
    internal fun startAfterBoot(context: Context) = detectBackend(context, Startup.BOOT)

    internal val isActivityForeground: Boolean get() = activityForeground.get()

    /**
     * Called by NotificationListenerService on connect: attaches to a running Magisk
     * daemon without starting the non-root foreground service when unrooted.
     */
    fun probeMagiskSilently(context: Context) {
        val ctx = context.applicationContext
        syncAppPreferences(ctx)
        if (magiskBridge != null || serviceRef?.get() != null || embeddedStarting.get()) return
        thread(name = "lumapod-magisk-probe", isDaemon = true) {
            detectBackend(ctx, Startup.MAGISK_ONLY)
        }
    }

    private fun hasMagiskSystemOverlay(context: Context): Boolean {
        val overlayPath = "/system/app/LumaPod/LumaPod.apk"
        return context.applicationInfo.sourceDir == overlayPath || File(overlayPath).isFile
    }

    // A simultaneous notification-listener probe must not swallow an app or boot start.
    @Synchronized
    private fun detectBackend(context: Context, startup: Startup) {
        if (magiskBridge != null || embeddedStarting.get() || serviceRef?.get() != null) return
        val probeTimeout = if (startup == Startup.MAGISK_ONLY) 800 else 1200
        var initial = MagiskDaemonBridge.probe(timeoutMs = probeTimeout)
        if (initial == null && startup == Startup.APP && hasMagiskSystemOverlay(context)) {
            // Right after reboot, service.sh may still be waiting for PackageManager or DHCP
            // before launching lumapodd. Retry briefly instead of locking into non-root mode.
            val earlyBoot = SystemClock.elapsedRealtime() < 120_000L
            val maxRetries = if (earlyBoot) 16 else 3
            val retryDelayMs = if (earlyBoot) 500L else 400L
            for (attempt in 1..maxRetries) {
                try {
                    Thread.sleep(retryDelayMs)
                } catch (_: InterruptedException) {
                    Thread.currentThread().interrupt()
                    break
                }
                if (magiskBridge != null || embeddedStarting.get() || serviceRef?.get() != null) return
                initial = MagiskDaemonBridge.probe(timeoutMs = probeTimeout)
                if (initial != null) break
            }
        }
        if (initial != null) {
            activateMagiskMode(context, initial)
        } else if (startup != Startup.MAGISK_ONLY) {
            activateEmbeddedMode(context, fromBoot = startup == Startup.BOOT)
        }
    }

    fun onActivityResumed(context: Context) {
        val ctx = context.applicationContext
        activityForeground.set(true)
        syncAppPreferences(ctx)
        val bridge = magiskBridge
        if (bridge != null) {
            bridge.setForegroundActive(true)
            startMagiskNsd(ctx)
        } else {
            ensureStarted(ctx)
        }
    }

    fun onActivityPaused() {
        activityForeground.set(false)
        if (magiskBridge != null) {
            magiskBridge?.setForegroundActive(false)
            stopMagiskNsd()
        }
    }

    private fun activateMagiskMode(context: Context, initial: MagiskStateUpdate) {
        Log.i(TAG, "Detected Magisk daemon, activating Magisk system service mode")
        val bridge = MagiskDaemonBridge(magiskListener)
        magiskBridge = bridge
        applyMagiskUpdate(initial)
        bridge.setLocale(LumaLocale.magiskLocaleArg(context))
        if (activityForeground.get()) {
            bridge.setForegroundActive(true)
            startMagiskNsd(context)
        }
    }

    private fun activateEmbeddedMode(context: Context, fromBoot: Boolean) {
        if (!embeddedStarting.compareAndSet(false, true)) {
            return
        }
        Log.i(TAG, "Magisk daemon not present, activating non-root embedded mode")
        _uiState.update { it.copy(backendMode = BackendMode.EMBEDDED, engineError = "") }
        val intent = Intent(context, LumaForegroundService::class.java).setAction(
            if (fromBoot) LumaForegroundService.ACTION_BOOT else LumaForegroundService.ACTION_START
        )
        try {
            context.startForegroundService(intent)
        } catch (t: Throwable) {
            if (fromBoot) {
                embeddedStarting.set(false)
                Log.w(TAG, "Boot reconnect service start denied", t)
                return
            }
            Log.w(TAG, "startForegroundService failed, trying startService", t)
            try {
                context.startService(intent)
            } catch (e: Throwable) {
                embeddedStarting.set(false)
                Log.e(TAG, "startService failed", e)
                _uiState.update {
                    it.copy(
                        engineReady = false,
                        engineError = LumaLocale.localizedContext(context).getString(
                            R.string.msg_start_service_failed,
                            e.message ?: e.javaClass.simpleName
                        )
                    )
                }
            }
        }
    }

    private fun startMagiskNsd(context: Context) {
        if (magiskNsd != null) return
        try {
            magiskNsd = NsdDiscoveryHelper(context) { records ->
                magiskBridge?.observeBonjour(records)
            }.also { it.start() }
        } catch (t: Throwable) {
            Log.w(TAG, "NSD helper start failed in Magisk mode", t)
        }
    }

    private fun stopMagiskNsd() {
        try {
            magiskNsd?.stop()
        } catch (_: Throwable) {
        } finally {
            magiskNsd = null
        }
    }

    private fun applyMagiskUpdate(update: MagiskStateUpdate) {
        val snap = update.snapshot
        val screenActive = snap.connected &&
            (snap.lightMode == LightMode.SCREEN ||
                (snap.lightMode == LightMode.ALBUM && snap.track?.hasArtwork != true)) &&
            update.screenError.isBlank()

        _uiState.update { cur ->
            cur.copy(
                backendMode = BackendMode.MAGISK,
                engineReady = true,
                engineError = "",
                snapshot = snap,
                presets = update.presets,
                audioCaptureActive = update.route.isNotEmpty(),
                screenCaptureActive = screenActive,
                audioCaptureError = update.audioError,
                magiskRoute = update.route,
                magiskVolumeLinked = update.volumeLinked,
                magiskSystemVolume = update.systemVolume,
                magiskScreenError = update.screenError,
                hasMediaProjection = false,
                pcmFrames = update.frames,
                signalFrames = update.signalFrames,
                screenSamples = update.screenSamples,
                diagnosticLogs = update.logs ?: cur.diagnosticLogs
            )
        }
        if (update.commandError.isNotBlank()) {
            emitMessage(update.commandError)
        }
    }

    fun refreshPermissionStatus(context: Context) {
        val ctx = context.applicationContext
        val granted = LumaNotificationListener.isPermissionGranted(ctx)
        val volumeServiceEnabled = LumaVolumeKeyService.isServiceEnabled(ctx)
        val app = ctx as? LumaApplication
        val shouldAutoEnable = volumeServiceEnabled && pendingEnableVolumeKeyHijack.compareAndSet(true, false)
        if (shouldAutoEnable) {
            app?.saveVolumeKeyHijack(true)
        } else if (!volumeServiceEnabled) {
            LumaVolumeKeyService.dismissHudIfVisible()
        }
        val effectiveHijack = when {
            !volumeServiceEnabled -> false
            shouldAutoEnable -> true
            else -> app?.loadVolumeKeyHijack() ?: _uiState.value.volumeKeyHijackEnabled
        }
        _uiState.update {
            it.copy(
                notificationAccessGranted = granted,
                volumeKeyServiceEnabled = volumeServiceEnabled,
                volumeKeyHijackEnabled = effectiveHijack
            )
        }
    }

    fun onNotificationListenerStateChanged(connected: Boolean) {
        _uiState.update { it.copy(notificationAccessGranted = connected) }
    }

    fun onVolumeKeyServiceStateChanged(connected: Boolean) {
        val ctx = appContext
        val app = ctx as? LumaApplication
        if (connected) {
            val autoEnabled = pendingEnableVolumeKeyHijack.compareAndSet(true, false)
            if (autoEnabled) {
                app?.saveVolumeKeyHijack(true)
            }
            val hijack = autoEnabled || (app?.loadVolumeKeyHijack() ?: _uiState.value.volumeKeyHijackEnabled)
            _uiState.update {
                it.copy(
                    volumeKeyServiceEnabled = true,
                    volumeKeyHijackEnabled = hijack
                )
            }
        } else {
            LumaVolumeKeyService.dismissHudIfVisible()
            _uiState.update {
                it.copy(
                    volumeKeyServiceEnabled = false,
                    volumeKeyHijackEnabled = false
                )
            }
        }
    }

    fun armVolumeKeyHijackOnGrant(armed: Boolean) {
        pendingEnableVolumeKeyHijack.set(armed)
    }

    fun setVolumeKeyHijack(context: Context, enabled: Boolean) {
        val ctx = context.applicationContext
        val app = ctx as? LumaApplication
        if (!enabled) {
            pendingEnableVolumeKeyHijack.set(false)
            app?.saveVolumeKeyHijack(false)
            LumaVolumeKeyService.dismissHudIfVisible()
            _uiState.update { it.copy(volumeKeyHijackEnabled = false) }
            return
        }
        val serviceEnabled = LumaVolumeKeyService.isServiceEnabled(ctx)
        if (serviceEnabled) {
            pendingEnableVolumeKeyHijack.set(false)
            app?.saveVolumeKeyHijack(true)
            _uiState.update {
                it.copy(
                    volumeKeyServiceEnabled = true,
                    volumeKeyHijackEnabled = true
                )
            }
        }
    }

    fun setThemeMode(context: Context, mode: ThemeMode) {
        (context.applicationContext as? LumaApplication)?.saveThemeMode(mode)
        _uiState.update { it.copy(themeMode = mode) }
    }

    fun setDynamicColor(context: Context, enabled: Boolean) {
        (context.applicationContext as? LumaApplication)?.saveDynamicColor(enabled)
        _uiState.update { it.copy(dynamicColor = enabled) }
    }

    fun setAppLanguage(context: Context, language: AppLanguage): Boolean {
        val ctx = context.applicationContext
        val needsRecreate = LumaLocale.applyAppLanguage(context, language)
        _uiState.update { it.copy(appLanguage = language) }
        (ctx as? LumaApplication)?.createNotificationChannels(ctx)
        magiskBridge?.setLocale(LumaLocale.magiskLocaleArg(ctx))
        serviceRef?.get()?.onLocaleChanged()
        return needsRecreate
    }

    fun onCaptureConsentStarted() {
        serviceRef?.get()?.cancelBootPrompt()
    }

    fun startProjectionAndConnect(
        resultCode: Int,
        data: Intent,
        deviceId: String?
    ) {
        if (magiskBridge != null) {
            if (!deviceId.isNullOrBlank()) magiskBridge?.connect(deviceId)
            return
        }
        serviceRef?.get()?.attachMediaProjection(resultCode, data, deviceId)
    }

    fun connectDirect(deviceId: String) {
        magiskBridge?.let {
            it.connect(deviceId)
            return
        }
        serviceRef?.get()?.connectDevice(deviceId)
    }

    fun disconnect() {
        magiskBridge?.let {
            it.disconnect()
            return
        }
        serviceRef?.get()?.disconnectSession()
    }

    fun refresh() {
        magiskBridge?.let {
            it.refresh()
            magiskNsd?.restart()
            return
        }
        serviceRef?.get()?.refreshDiscovery()
    }

    fun addManualDevice(host: String, name: String, port: Int, password: String) {
        magiskBridge?.let {
            it.addManualDevice(host, name, port, password)
            return
        }
        serviceRef?.get()?.engine?.addManualDevice(host, name, port, password)
    }

    fun removeManualDevice(deviceId: String) {
        magiskBridge?.let {
            it.removeManualDevice(deviceId)
            return
        }
        serviceRef?.get()?.engine?.removeManualDevice(deviceId)
    }

    fun setVolume(percent: Double) {
        magiskBridge?.let {
            it.setVolume(percent)
            return
        }
        serviceRef?.get()?.engine?.setVolume(percent)
    }

    fun submitPin(code: String) {
        magiskBridge?.let {
            it.submitPin(code)
            return
        }
        serviceRef?.get()?.engine?.submitPin(code)
    }

    fun submitPassword(deviceId: String, targetId: String, password: String) {
        magiskBridge?.let {
            it.submitPassword(deviceId, targetId, password)
            return
        }
        serviceRef?.get()?.engine?.submitPassword(deviceId, targetId, password)
    }

    fun cancelPairing() {
        magiskBridge?.let {
            it.cancelPairing()
            return
        }
        serviceRef?.get()?.engine?.cancelPairing()
    }

    fun setLightMode(mode: LightMode) {
        magiskBridge?.let {
            it.setLightMode(mode)
            return
        }
        serviceRef?.get()?.engine?.setLightMode(mode)
    }

    fun selectPreset(presetId: String) {
        magiskBridge?.let {
            it.selectPreset(presetId)
            return
        }
        serviceRef?.get()?.engine?.selectPreset(presetId)
    }

    fun setCustomColors(colors: List<String>) {
        magiskBridge?.let {
            it.setCustomColors(colors)
            return
        }
        serviceRef?.get()?.engine?.setCustomColors(colors)
    }

    fun setCustomColorAt(index: Int, hex: String) {
        magiskBridge?.let {
            it.setCustomColorAt(index, hex)
            return
        }
        serviceRef?.get()?.engine?.setCustomColorAt(index, hex)
    }

    fun importCustomImage(name: String, bytes: ByteArray) {
        magiskBridge?.let {
            it.importCustomImage(name, bytes)
            return
        }
        serviceRef?.get()?.engine?.importCustomImage(name, bytes)
    }

    fun setAutoConnectLast(enabled: Boolean) {
        magiskBridge?.let {
            it.setAutoConnectLast(enabled)
            return
        }
        serviceRef?.get()?.engine?.setAutoConnectLast(enabled)
    }

    fun setStutterNotify(enabled: Boolean) {
        magiskBridge?.let {
            it.setStutterNotify(enabled)
            return
        }
        serviceRef?.get()?.engine?.setStutterNotify(enabled)
    }

    fun setLatency(mode: String, latencyMs: Int = 0) {
        magiskBridge?.let {
            it.setLatency(mode, latencyMs)
            return
        }
        serviceRef?.get()?.engine?.setLatency(mode, latencyMs)
    }

    fun readLogs() {
        magiskBridge?.let {
            it.readLogs(140)
            return
        }
        serviceRef?.get()?.engine?.readLogs(140)
    }

    fun updateMediaTrack(
        title: String,
        artist: String,
        album: String,
        source: String,
        artworkBytes: ByteArray?
    ) {
        magiskBridge?.let {
            it.updateMediaTrack(title, artist, album, source, artworkBytes)
            return
        }
        serviceRef?.get()?.engine?.updateMediaTrack(title, artist, album, source, artworkBytes)
    }

    fun clearMediaTrack() {
        magiskBridge?.let {
            it.clearMediaTrack()
            return
        }
        serviceRef?.get()?.engine?.clearMediaTrack()
    }

    fun stopServiceCompletely(context: Context) {
        val bridge = magiskBridge
        if (bridge != null) {
            bridge.disconnect()
            bridge.setForegroundActive(false)
            stopMagiskNsd()
            return
        }
        serviceRef?.get()?.stopSelfGracefully()
            ?: context.stopService(Intent(context, LumaForegroundService::class.java))
        _uiState.update { it.copy(backendMode = BackendMode.DETECTING) }
    }
}

class LumaForegroundService : Service(), GoEngineBridge.Listener {

    companion object {
        private const val TAG = "LumaForegroundService"
        private const val NOTIF_ID = 4102

        const val ACTION_START = "com.lumapod.action.START"
        const val ACTION_BOOT = "com.lumapod.action.BOOT"
        const val ACTION_DISCONNECT = "com.lumapod.action.DISCONNECT"
        const val ACTION_TOGGLE_LIGHT = "com.lumapod.action.TOGGLE_LIGHT"
        const val ACTION_STOP_SERVICE = "com.lumapod.action.STOP_SERVICE"
    }

    internal var engine: GoEngineBridge? = null
        private set

    private var nsdHelper: NsdDiscoveryHelper? = null
    private var capturer: AudioScreenCapturer? = null
    private var wakeLock: PowerManager.WakeLock? = null
    private val serviceScope = MainScope()
    private var bootJob: Job? = null
    private var bootPrompt: Job? = null
    private var bootReceiverEnabled: Boolean? = null
    private var volumeReceiverRegistered = false
    @Volatile private var lastNotifKey: String = ""
    @Volatile private var lastStutterAlertSeq: Long = 0L

    private val volumeReceiver = object : BroadcastReceiver() {
        override fun onReceive(context: Context?, intent: Intent?) {
            if (!LocalSpeakerMuteGuard.isMutedByUs) return
            if (LocalSpeakerMuteGuard.isSelfInducedChange()) return
            val ui = LumaServiceHost.uiState.value
            if (!ui.snapshot.connected || !ui.audioCaptureActive) return
            val stream = intent?.getIntExtra("android.media.EXTRA_VOLUME_STREAM_TYPE", -1) ?: -1
            if (stream != -1 && stream != AudioManager.STREAM_MUSIC) return

            val am = getSystemService(AudioManager::class.java) ?: return
            val curVol = am.getStreamVolume(AudioManager.STREAM_MUSIC)
            val muted = am.isStreamMute(AudioManager.STREAM_MUSIC)
            if (curVol > 0 || !muted) {
                LocalSpeakerMuteGuard.enforceSilent(this@LumaForegroundService)
            }
        }
    }

    override fun attachBaseContext(base: Context) {
        super.attachBaseContext(LumaLocale.wrap(base))
    }

    private fun localized(): Context = LumaLocale.localizedContext(this)

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onCreate() {
        super.onCreate()
        LocalSpeakerMuteGuard.restore(this)
        LumaServiceHost.attach(this)
        if (!promoteForeground(withMediaProjection = false)) {
            stopSelf()
            return
        }
        registerVolumeGuardReceiver()

        capturer = AudioScreenCapturer(
            context = this,
            openPcmSocket = { engine?.openPcmSocket() },
            onScreenRgb = { rgb, fallback -> engine?.sendScreenFrame(rgb, fallback) },
            onStateChanged = { audioActive, screenActive, error ->
                LumaServiceHost.updateState {
                    it.copy(
                        audioCaptureActive = audioActive,
                        screenCaptureActive = screenActive,
                        audioCaptureError = error,
                        hasMediaProjection = capturer?.isActive == true
                    )
                }
                syncLocalSpeakerMute()
                if (error.isNotBlank()) {
                    LumaServiceHost.emitMessage(error)
                }
                updateNotification()
            },
            onProjectionStopped = {
                LocalSpeakerMuteGuard.restore(this)
                LumaServiceHost.updateState {
                    it.copy(
                        audioCaptureActive = false,
                        screenCaptureActive = false,
                        hasMediaProjection = false
                    )
                }
                promoteForeground(withMediaProjection = false)
            }
        )
    }

    private fun startEngine() {
        if (engine != null) return
        val bridge = GoEngineBridge(this, this)
        engine = bridge
        bridge.start()
    }

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        if (capturer == null) return START_NOT_STICKY
        when (intent?.action) {
            ACTION_BOOT -> if (LumaServiceHost.isActivityForeground) onAppOpened() else startBootReconnect()
            ACTION_DISCONNECT -> if (bootJob != null) stopSelfGracefully() else disconnectSession()
            ACTION_TOGGLE_LIGHT -> toggleLightFromNotification()
            ACTION_STOP_SERVICE -> stopSelfGracefully()
            else -> onAppOpened()
        }
        return if (bootJob != null) START_NOT_STICKY else START_STICKY
    }

    internal fun onAppOpened() {
        bootJob?.cancel()
        bootJob = null
        if (capturer != null) startEngine()
    }

    private fun startBootReconnect() {
        if (engine != null || bootJob != null) return
        bootJob = serviceScope.launch {
            updateNotification(force = true)
            waitForBootNetwork()
            startEngine()
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
                bootPrompt = launch { requestBootCapture(this@LumaForegroundService) }
            }
            // Allow the controller's 60s discovery window plus engine startup.
            // Stop an unattended service once idle, never during a live session.
            delay(75_000)
            LumaServiceHost.uiState.first {
                val snap = it.snapshot
                !it.engineReady || (!snap.autoConnectWaiting && !snap.connected &&
                    !snap.busy && !snap.reconnecting && snap.pairing == null)
            }
            stopSelf()
        }
    }

    internal fun cancelBootPrompt() {
        bootPrompt?.cancel()
        bootPrompt = null
    }

    // Manual IP targets dial immediately on engine startup. Give Wi-Fi/Ethernet
    // time to acquire an address, without requiring validated Internet access.
    private suspend fun waitForBootNetwork() {
        val manager = getSystemService(ConnectivityManager::class.java) ?: return
        val ready = CompletableDeferred<Unit>()
        val callback = object : ConnectivityManager.NetworkCallback() {
            override fun onLinkPropertiesChanged(network: Network, properties: LinkProperties) {
                if (properties.linkAddresses.any { !it.address.isLinkLocalAddress }) {
                    ready.complete(Unit)
                }
            }
        }
        val request = NetworkRequest.Builder()
            .addTransportType(NetworkCapabilities.TRANSPORT_WIFI)
            .addTransportType(NetworkCapabilities.TRANSPORT_ETHERNET)
            .build()
        try {
            manager.registerNetworkCallback(request, callback)
        } catch (e: RuntimeException) {
            Log.w(TAG, "Cannot observe boot network, starting discovery immediately", e)
            return
        }
        try {
            withTimeoutOrNull(60_000) { ready.await() }
        } finally {
            try {
                manager.unregisterNetworkCallback(callback)
            } catch (e: RuntimeException) {
                Log.w(TAG, "Cannot unregister boot network callback", e)
            }
        }
    }

    override fun onTaskRemoved(rootIntent: Intent?) {
        if (!LumaServiceHost.uiState.value.snapshot.connected) {
            LocalSpeakerMuteGuard.restore(this)
        }
        super.onTaskRemoved(rootIntent)
    }

    override fun onDestroy() {
        serviceScope.cancel()
        unregisterVolumeGuardReceiver()
        LocalSpeakerMuteGuard.restore(this)
        capturer?.stop()
        nsdHelper?.stop()
        engine?.stop()
        releaseWakeLock()
        LumaServiceHost.updateState {
            it.copy(
                engineReady = false,
                audioCaptureActive = false,
                screenCaptureActive = false,
                hasMediaProjection = false
            )
        }
        LumaServiceHost.detach(this)
        super.onDestroy()
    }

    fun attachMediaProjection(
        resultCode: Int,
        data: Intent,
        deviceId: String?
    ) {
        // Android 14+ requires starting foreground with MEDIA_PROJECTION type
        // strictly BEFORE calling getMediaProjection().
        if (!promoteForeground(withMediaProjection = true)) return
        val mgr = getSystemService(Context.MEDIA_PROJECTION_SERVICE) as? MediaProjectionManager
        val mp = try {
            mgr?.getMediaProjection(resultCode, data)
        } catch (t: Throwable) {
            Log.e(TAG, "getMediaProjection failed", t)
            LumaServiceHost.emitMessage(
                localized().getString(R.string.msg_projection_failed, t.message ?: t.javaClass.simpleName)
            )
            null
        }
        if (mp == null) {
            promoteForeground(withMediaProjection = false)
            return
        }
        capturer?.start(mp)
        syncScreenSampling(LumaServiceHost.uiState.value.snapshot)
        LumaServiceHost.updateState { it.copy(hasMediaProjection = true) }
        if (!deviceId.isNullOrBlank()) {
            engine?.connect(deviceId)
        }
        syncLocalSpeakerMute()
        updateNotification(force = true)
    }

    fun connectDevice(deviceId: String) {
        engine?.connect(deviceId)
    }

    fun disconnectSession() {
        cancelBootPrompt()
        engine?.disconnect()
        LocalSpeakerMuteGuard.restore(this)
        LumaVolumeKeyService.dismissHudIfVisible()
        capturer?.stop()
        releaseWakeLock()
        promoteForeground(withMediaProjection = false)
        LumaServiceHost.updateState {
            it.copy(
                audioCaptureActive = false,
                screenCaptureActive = false,
                hasMediaProjection = false,
                audioCaptureError = ""
            )
        }
    }

    fun refreshDiscovery() {
        engine?.refresh()
        nsdHelper?.restart()
    }

    fun onLocaleChanged() {
        engine?.setLocale(LumaLocale.resolveEffectiveTag(this))
        updateNotification(force = true)
    }

    fun stopSelfGracefully() {
        disconnectSession()
        stopForeground(STOP_FOREGROUND_REMOVE)
        stopSelf()
    }

    private fun toggleLightFromNotification() {
        val snap = LumaServiceHost.uiState.value.snapshot
        if (snap.isLit) {
            engine?.setLightMode(LightMode.OFF)
        } else if (snap.screenBeforeOff) {
            engine?.setLightMode(LightMode.SCREEN)
        } else {
            engine?.selectPreset(snap.presetId)
        }
    }

    private fun syncBootReceiver(snapshot: EngineSnapshot) {
        val enabled = snapshot.autoConnectLast && snapshot.lastConnectedId.isNotBlank()
        if (enabled == bootReceiverEnabled) return
        BootCompletedReceiver.setEnabled(this, enabled)
        bootReceiverEnabled = enabled
    }

    override fun onEngineReady(pcmSocketName: String, snapshot: EngineSnapshot, presets: List<Preset>) {
        syncBootReceiver(snapshot)
        // Start native discovery only after the engine can accept the first records.
        serviceScope.launch {
            nsdHelper = NsdDiscoveryHelper(this@LumaForegroundService) { records ->
                engine?.observeBonjour(records)
            }.also { it.start() }
        }
        LumaServiceHost.updateState {
            it.copy(
                backendMode = BackendMode.EMBEDDED,
                engineReady = true,
                engineError = "",
                snapshot = snapshot,
                presets = presets
            )
        }
        syncScreenSampling(snapshot)
        updateNotification()
    }

    override fun onSnapshot(
        snapshot: EngineSnapshot,
        pcmFrames: Long,
        signalFrames: Long,
        screenSamples: Long
    ) {
        syncBootReceiver(snapshot)
        val prevScreenColors = LumaServiceHost.uiState.value.snapshot.screenColors
        if (snapshot.screenColors != null && snapshot.screenColors != prevScreenColors) {
            Log.i(TAG, "Screen glow palette updated: ${snapshot.screenColors} (samples=$screenSamples)")
        }
        LumaServiceHost.updateState {
            it.copy(
                backendMode = BackendMode.EMBEDDED,
                engineReady = true,
                snapshot = snapshot,
                pcmFrames = pcmFrames,
                signalFrames = signalFrames,
                screenSamples = screenSamples
            )
        }
        if (snapshot.connected) {
            acquireWakeLock()
        } else {
            releaseWakeLock()
            LumaVolumeKeyService.dismissHudIfVisible()
        }
        syncLocalSpeakerMute()
        syncScreenSampling(snapshot)
        if (snapshot.stutterAlertSeq > 0L && snapshot.stutterAlertSeq > lastStutterAlertSeq) {
            lastStutterAlertSeq = snapshot.stutterAlertSeq
            StutterNotifier.notify(this, snapshot.latencyMs)
        }
        updateNotification()
    }

    override fun onCommandError(message: String) {
        LumaServiceHost.emitMessage(message)
    }

    override fun onLogs(logs: String) {
        LumaServiceHost.updateState { it.copy(diagnosticLogs = logs) }
    }

    override fun onEngineExited(reason: String) {
        LocalSpeakerMuteGuard.restore(this)
        LumaServiceHost.updateState {
            it.copy(engineReady = false, engineError = reason)
        }
        LumaServiceHost.emitMessage(reason)
        updateNotification(force = true)
        serviceScope.launch {
            if (bootJob != null) stopSelf()
        }
    }

    private fun syncLocalSpeakerMute() {
        val ui = LumaServiceHost.uiState.value
        if (ui.snapshot.connected && ui.audioCaptureActive) {
            LocalSpeakerMuteGuard.mute(this)
        } else {
            LocalSpeakerMuteGuard.restore(this)
        }
    }

    private fun registerVolumeGuardReceiver() {
        if (volumeReceiverRegistered) return
        val filter = IntentFilter().apply {
            addAction("android.media.VOLUME_CHANGED_ACTION")
            addAction("android.media.STREAM_MUTE_CHANGED_ACTION")
        }
        try {
            ContextCompat.registerReceiver(
                this,
                volumeReceiver,
                filter,
                ContextCompat.RECEIVER_EXPORTED
            )
            volumeReceiverRegistered = true
        } catch (t: Throwable) {
            Log.w(TAG, "Failed to register volume guard receiver", t)
        }
    }

    private fun unregisterVolumeGuardReceiver() {
        if (!volumeReceiverRegistered) return
        try {
            unregisterReceiver(volumeReceiver)
        } catch (_: Throwable) {
        } finally {
            volumeReceiverRegistered = false
        }
    }

    private fun syncScreenSampling(snapshot: EngineSnapshot) {
        val cap = capturer ?: return
        val mode = when {
            !snapshot.connected || !cap.isActive -> AudioScreenCapturer.ScreenMode.NONE
            snapshot.lightMode == LightMode.SCREEN -> AudioScreenCapturer.ScreenMode.SCREEN
            snapshot.lightMode == LightMode.ALBUM && snapshot.track?.hasArtwork != true ->
                AudioScreenCapturer.ScreenMode.FALLBACK
            else -> AudioScreenCapturer.ScreenMode.NONE
        }
        cap.setScreenSamplingMode(mode)
    }

    private fun promoteForeground(withMediaProjection: Boolean): Boolean {
        val notif = buildNotification()
        // Boot starts only a network device session. Playback/projection require
        // a user-initiated capture session and cannot be started at boot on API 35+.
        val fgsType = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
            if (withMediaProjection) {
                ServiceInfo.FOREGROUND_SERVICE_TYPE_MEDIA_PLAYBACK or
                    ServiceInfo.FOREGROUND_SERVICE_TYPE_MEDIA_PROJECTION
            } else {
                ServiceInfo.FOREGROUND_SERVICE_TYPE_CONNECTED_DEVICE
            }
        } else {
            0
        }
        return try {
            ServiceCompat.startForeground(this, NOTIF_ID, notif, fgsType)
            true
        } catch (t: Throwable) {
            Log.e(TAG, "startForeground failed (withMediaProjection=$withMediaProjection)", t)
            LumaServiceHost.emitMessage(
                localized().getString(R.string.msg_fgs_start_failed, t.message ?: t.javaClass.simpleName)
            )
            false
        }
    }

    private fun updateNotification(force: Boolean = false) {
        val key = notificationSignature()
        if (!force && key == lastNotifKey) return
        lastNotifKey = key
        val mgr = getSystemService(NotificationManager::class.java) ?: return
        mgr.notify(NOTIF_ID, buildNotification())
    }

    private fun notificationSignature(): String {
        val ui = LumaServiceHost.uiState.value
        val snap = ui.snapshot
        return "${snap.connected}|${snap.reconnecting}|${snap.busy}|${snap.activeDeviceName}|" +
            "${ui.audioCaptureActive}|${snap.activeVolume.toInt()}|${snap.lightMode.wire}|" +
            "${snap.isLit}|${snap.devices.size}|${snap.autoConnectWaiting}|${snap.pairing?.kind}|" +
            "${ui.engineReady}|${LumaLocale.resolveEffectiveTag(this)}"
    }

    private fun buildNotification(): Notification {
        val resCtx = localized()
        val ui = LumaServiceHost.uiState.value
        val snap = ui.snapshot
        val openIntent = PendingIntent.getActivity(
            this,
            0,
            Intent(this, MainActivity::class.java).addFlags(Intent.FLAG_ACTIVITY_SINGLE_TOP),
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
        )

        val defaultDevice = resCtx.getString(R.string.device_default_name)
        val lightShort = resCtx.getString(snap.lightMode.shortLabelRes)
        val title = when {
            bootJob != null && engine == null -> resCtx.getString(R.string.notif_title_wait_lan)
            snap.connected -> resCtx.getString(
                R.string.notif_title_connected,
                snap.activeDeviceName.ifBlank { defaultDevice }
            )
            snap.reconnecting -> resCtx.getString(R.string.notif_title_reconnecting)
            snap.busy -> resCtx.getString(R.string.notif_title_connecting)
            snap.autoConnectWaiting -> resCtx.getString(R.string.notif_title_searching_last)
            else -> resCtx.getString(R.string.notif_title_standby)
        }

        val subtitle = when {
            bootJob != null && engine == null -> resCtx.getString(R.string.notif_sub_wait_lan)
            snap.connected && ui.audioCaptureActive ->
                resCtx.getString(R.string.notif_sub_streaming, snap.activeVolume.toInt(), lightShort)
            snap.connected && Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q ->
                resCtx.getString(R.string.notif_sub_tap_capture)
            snap.connected -> resCtx.getString(R.string.notif_sub_connected_mode, lightShort)
            snap.pairing != null -> resCtx.getString(R.string.notif_sub_pairing)
            snap.devices.isNotEmpty() ->
                resCtx.getString(R.string.notif_sub_found, snap.devices.size)
            else ->
                resCtx.getString(R.string.notif_sub_scanning)
        }

        val builder = NotificationCompat.Builder(this, LumaApplication.CHANNEL_STREAM)
            .setSmallIcon(R.drawable.ic_stat_lumapod)
            .setContentTitle(title)
            .setContentText(subtitle)
            .setContentIntent(openIntent)
            .setOngoing(snap.connected || snap.busy || ui.audioCaptureActive)
            .setSilent(true)
            .setCategory(NotificationCompat.CATEGORY_SERVICE)
            .setVisibility(NotificationCompat.VISIBILITY_PUBLIC)

        if (snap.connected || snap.busy) {
            if (snap.connected && !ui.audioCaptureActive && Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
                builder.addAction(
                    0,
                    resCtx.getString(R.string.notif_action_enable_capture),
                    capturePendingIntent(this, snap.activeDeviceId)
                )
            }
            val discIntent = PendingIntent.getService(
                this,
                1,
                Intent(this, LumaForegroundService::class.java).setAction(ACTION_DISCONNECT),
                PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
            )
            builder.addAction(0, resCtx.getString(R.string.notif_action_disconnect), discIntent)

            val lightIntent = PendingIntent.getService(
                this,
                2,
                Intent(this, LumaForegroundService::class.java).setAction(ACTION_TOGGLE_LIGHT),
                PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
            )
            builder.addAction(
                0,
                resCtx.getString(if (snap.isLit) R.string.notif_action_light_off else R.string.notif_action_light_on),
                lightIntent
            )
        } else {
            val stopIntent = PendingIntent.getService(
                this,
                3,
                Intent(this, LumaForegroundService::class.java).setAction(ACTION_STOP_SERVICE),
                PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
            )
            builder.addAction(0, resCtx.getString(R.string.notif_action_stop_service), stopIntent)
        }

        return builder.build()
    }

    private fun acquireWakeLock() {
        if (wakeLock?.isHeld == true) return
        val pm = getSystemService(PowerManager::class.java) ?: return
        wakeLock = pm.newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, "LumaPod::Streaming").apply {
            setReferenceCounted(false)
            acquire(6 * 60 * 60 * 1000L)
        }
    }

    private fun releaseWakeLock() {
        try {
            wakeLock?.let { if (it.isHeld) it.release() }
        } catch (_: Throwable) {
        } finally {
            wakeLock = null
        }
    }
}
