// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.media

import android.accessibilityservice.AccessibilityService
import android.accessibilityservice.AccessibilityServiceInfo
import android.content.ComponentName
import android.content.Context
import android.media.AudioManager
import android.os.SystemClock
import android.provider.Settings
import android.util.Log
import android.view.KeyEvent
import android.view.accessibility.AccessibilityEvent
import com.lumapod.i18n.LumaLocale
import com.lumapod.model.BackendMode
import com.lumapod.model.LumaUiState
import com.lumapod.service.LumaServiceHost
import java.lang.ref.WeakReference
import kotlin.math.roundToInt

/**
 * Minimal AccessibilityService that ONLY filters hardware Volume Up / Volume Down
 * key events (canRetrieveWindowContent=false) so non-root mode can adjust HomePod
 * volume globally from any foreground app and display a native-style left-edge HUD.
 *
 * Strictly inactive in Magisk/root mode, when disconnected, when disabled in settings,
 * or during phone/VoIP calls.
 */
class LumaVolumeKeyService : AccessibilityService() {

    companion object {
        private const val TAG = "LumaVolumeKeyService"
        private const val VOLUME_STEP = 4.0
        private const val OPTIMISTIC_HOLD_MS = 750L

        @Volatile
        private var instanceRef: WeakReference<LumaVolumeKeyService>? = null

        fun isRunning(): Boolean = instanceRef?.get() != null

        fun isServiceEnabled(context: Context): Boolean {
            if (isRunning()) return true
            val enabled = Settings.Secure.getString(
                context.contentResolver,
                Settings.Secure.ENABLED_ACCESSIBILITY_SERVICES
            ).orEmpty()
            if (enabled.isBlank()) return false
            val cn = ComponentName(context, LumaVolumeKeyService::class.java)
            val full = cn.flattenToString()
            val short = cn.flattenToShortString()
            return enabled.split(':').any { entry ->
                val trimmed = entry.trim()
                trimmed.equals(full, ignoreCase = true) || trimmed.equals(short, ignoreCase = true)
            }
        }

        fun dismissHudIfVisible() {
            instanceRef?.get()?.dismissHud()
        }
    }

    private var hudOverlay: VolumeHudOverlay? = null
    private var optimisticVolume: Double = 50.0
    private var savedNonZeroVolume: Double = 50.0
    private var lastAdjustElapsedMs: Long = 0L

    private var interceptedVolUp = false
    private var interceptedVolDown = false

    override fun onServiceConnected() {
        super.onServiceConnected()
        instanceRef = WeakReference(this)
        try {
            serviceInfo = serviceInfo?.apply {
                flags = flags or AccessibilityServiceInfo.FLAG_REQUEST_FILTER_KEY_EVENTS
            }
        } catch (t: Throwable) {
            Log.w(TAG, "Unable to reinforce key-filter flag: ${t.message}")
        }
        hudOverlay = VolumeHudOverlay(
            context = this,
            onVolumeScrubbed = { vol -> handleHudVolumeScrub(vol) },
            onToggleMute = { handleHudToggleMute() }
        )
        LumaServiceHost.onVolumeKeyServiceStateChanged(true)
        Log.i(TAG, "Volume key accessibility service connected")
    }

    override fun onAccessibilityEvent(event: AccessibilityEvent?) = Unit

    override fun onInterrupt() = Unit

    override fun onUnbind(intent: android.content.Intent?): Boolean {
        teardown()
        return super.onUnbind(intent)
    }

    override fun onDestroy() {
        teardown()
        super.onDestroy()
    }

    private fun teardown() {
        dismissHud()
        hudOverlay = null
        if (instanceRef?.get() === this) {
            instanceRef = null
        }
        interceptedVolUp = false
        interceptedVolDown = false
        LumaServiceHost.onVolumeKeyServiceStateChanged(false)
    }

    internal fun dismissHud() {
        hudOverlay?.dismissImmediate()
    }

    override fun onKeyEvent(event: KeyEvent): Boolean {
        val keyCode = event.keyCode
        if (keyCode != KeyEvent.KEYCODE_VOLUME_UP && keyCode != KeyEvent.KEYCODE_VOLUME_DOWN) {
            return false
        }

        val state = LumaServiceHost.uiState.value
        val activeNonRootHijack = state.backendMode == BackendMode.EMBEDDED &&
            state.volumeKeyHijackEnabled &&
            state.snapshot.connected &&
            isNormalAudioMode()

        return when (event.action) {
            KeyEvent.ACTION_DOWN -> {
                if (!activeNonRootHijack) {
                    setIntercepted(keyCode, false)
                    false
                } else {
                    setIntercepted(keyCode, true)
                    val delta = if (keyCode == KeyEvent.KEYCODE_VOLUME_UP) VOLUME_STEP else -VOLUME_STEP
                    stepHomePodVolume(delta, state)
                    true
                }
            }
            KeyEvent.ACTION_UP -> {
                consumeIntercepted(keyCode)
            }
            else -> false
        }
    }

    private fun stepHomePodVolume(delta: Double, state: LumaUiState) {
        val now = SystemClock.elapsedRealtime()
        val base = if (now - lastAdjustElapsedMs < OPTIMISTIC_HOLD_MS) {
            optimisticVolume
        } else {
            state.snapshot.activeVolume.coerceIn(0.0, 100.0)
        }
        val next = (base + delta).roundToInt().toDouble().coerceIn(0.0, 100.0)
        optimisticVolume = next
        if (next > 0.5) savedNonZeroVolume = next
        lastAdjustElapsedMs = now

        LumaServiceHost.setVolume(next)
        hudOverlay?.showOrUpdate(
            volumePercent = next,
            themeMode = state.themeMode,
            dynamicColor = state.dynamicColor,
            speakerGlyph = resolveSpeakerGlyph(state)
        )
    }

    private fun handleHudVolumeScrub(volumePercent: Double) {
        val state = LumaServiceHost.uiState.value
        if (state.backendMode != BackendMode.EMBEDDED || !state.snapshot.connected) {
            dismissHud()
            return
        }
        val clamped = volumePercent.coerceIn(0.0, 100.0)
        optimisticVolume = clamped
        if (clamped > 0.5) savedNonZeroVolume = clamped
        lastAdjustElapsedMs = SystemClock.elapsedRealtime()
        LumaServiceHost.setVolume(clamped)
    }

    private fun handleHudToggleMute() {
        val state = LumaServiceHost.uiState.value
        if (state.backendMode != BackendMode.EMBEDDED || !state.snapshot.connected) {
            dismissHud()
            return
        }
        val now = SystemClock.elapsedRealtime()
        val current = if (now - lastAdjustElapsedMs < OPTIMISTIC_HOLD_MS) {
            optimisticVolume
        } else {
            state.snapshot.activeVolume.coerceIn(0.0, 100.0)
        }
        val next = if (current > 0.5) {
            savedNonZeroVolume = current
            0.0
        } else {
            savedNonZeroVolume.coerceIn(10.0, 100.0)
        }
        optimisticVolume = next
        lastAdjustElapsedMs = now
        LumaServiceHost.setVolume(next)
        hudOverlay?.showOrUpdate(
            volumePercent = next,
            themeMode = state.themeMode,
            dynamicColor = state.dynamicColor,
            speakerGlyph = resolveSpeakerGlyph(state)
        )
    }

    private fun resolveSpeakerGlyph(state: LumaUiState): VolumeHudOverlay.SpeakerGlyph {
        val snap = state.snapshot
        val activeDevice = snap.devices.firstOrNull { it.id == snap.activeDeviceId }
            ?: snap.devices.firstOrNull { it.connected }
        val model = activeDevice?.model.orEmpty()
        val name = activeDevice?.name?.ifBlank { snap.activeDeviceName } ?: snap.activeDeviceName
        val isMini = model.contains("mini", ignoreCase = true) ||
            model.contains("AudioAccessory5", ignoreCase = true) ||
            model.contains("AudioAccessory11", ignoreCase = true) ||
            ((activeDevice?.manual == true || LumaLocale.isManualModelPlaceholder(model)) &&
                name.contains("mini", ignoreCase = true))
        return if (isMini) VolumeHudOverlay.SpeakerGlyph.HOMEPOD_MINI else VolumeHudOverlay.SpeakerGlyph.HOMEPOD
    }

    private fun isNormalAudioMode(): Boolean {
        val am = getSystemService(AudioManager::class.java) ?: return true
        return am.mode == AudioManager.MODE_NORMAL
    }

    private fun setIntercepted(keyCode: Int, intercepted: Boolean) {
        if (keyCode == KeyEvent.KEYCODE_VOLUME_UP) {
            interceptedVolUp = intercepted
        } else {
            interceptedVolDown = intercepted
        }
    }

    private fun consumeIntercepted(keyCode: Int): Boolean {
        return if (keyCode == KeyEvent.KEYCODE_VOLUME_UP) {
            val prev = interceptedVolUp
            interceptedVolUp = false
            prev
        } else {
            val prev = interceptedVolDown
            interceptedVolDown = false
            prev
        }
    }
}
