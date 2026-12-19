// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.media

import android.content.Context
import android.media.AudioManager
import android.util.Log

/**
 * Mutes the device's local STREAM_MUSIC speaker while non-root AudioPlaybackCapture
 * is forwarding audio to HomePod, and reliably restores the user's previous volume
 * and mute state on disconnect or after an unexpected process kill.
 *
 * On Android 10+, AudioPlaybackCapture's REMOTE_SUBMIX output thread runs at fixed
 * 0 dB independent of speaker STREAM_MUSIC volume, so muting STREAM_MUSIC silences
 * the local speaker without attenuating the captured PCM forwarded to HomePod.
 */
object LocalSpeakerMuteGuard {
    private const val TAG = "LocalSpeakerMuteGuard"
    private const val PREFS = "lumapod_mute_guard"
    private const val KEY_MUTED_BY_US = "muted_by_us"
    private const val KEY_SAVED_VOLUME = "saved_volume"
    private const val KEY_WAS_MUTED = "was_muted"

    @Volatile
    private var mutedByUs: Boolean = false

    @Volatile
    private var suppressBroadcastUntilMs: Long = 0L

    val isMutedByUs: Boolean get() = mutedByUs

    fun isSelfInducedChange(): Boolean =
        android.os.SystemClock.elapsedRealtime() < suppressBroadcastUntilMs

    @Synchronized
    fun mute(context: Context) {
        val am = context.applicationContext.getSystemService(AudioManager::class.java) ?: return
        val prefs = context.applicationContext.getSharedPreferences(PREFS, Context.MODE_PRIVATE)

        if (!mutedByUs) {
            val persisted = prefs.getBoolean(KEY_MUTED_BY_US, false)
            if (!persisted) {
                val curVol = am.getStreamVolume(AudioManager.STREAM_MUSIC)
                val wasMuted = am.isStreamMute(AudioManager.STREAM_MUSIC)
                prefs.edit()
                    .putBoolean(KEY_MUTED_BY_US, true)
                    .putInt(KEY_SAVED_VOLUME, curVol)
                    .putBoolean(KEY_WAS_MUTED, wasMuted)
                    .apply()
                Log.i(TAG, "Saved local STREAM_MUSIC state (vol=$curVol, muted=$wasMuted) before muting")
            }
            mutedByUs = true
        }

        applySilent(am)
    }

    @Synchronized
    fun enforceSilent(context: Context) {
        if (!mutedByUs) return
        val am = context.applicationContext.getSystemService(AudioManager::class.java) ?: return
        applySilent(am)
    }

    @Synchronized
    fun restore(context: Context) {
        val ctx = context.applicationContext
        val prefs = ctx.getSharedPreferences(PREFS, Context.MODE_PRIVATE)
        val shouldRestore = mutedByUs || prefs.getBoolean(KEY_MUTED_BY_US, false)
        if (!shouldRestore) return

        val savedVol = prefs.getInt(KEY_SAVED_VOLUME, -1)
        val wasMuted = prefs.getBoolean(KEY_WAS_MUTED, false)

        mutedByUs = false
        prefs.edit()
            .putBoolean(KEY_MUTED_BY_US, false)
            .remove(KEY_SAVED_VOLUME)
            .remove(KEY_WAS_MUTED)
            .apply()

        val am = ctx.getSystemService(AudioManager::class.java) ?: return
        suppressBroadcastUntilMs = android.os.SystemClock.elapsedRealtime() + 500L
        try {
            if (!wasMuted) {
                am.adjustStreamVolume(AudioManager.STREAM_MUSIC, AudioManager.ADJUST_UNMUTE, 0)
                if (savedVol > 0) {
                    val maxVol = am.getStreamMaxVolume(AudioManager.STREAM_MUSIC)
                    am.setStreamVolume(AudioManager.STREAM_MUSIC, savedVol.coerceIn(0, maxVol), 0)
                }
            }
            Log.i(TAG, "Restored local STREAM_MUSIC state (vol=$savedVol, wasMuted=$wasMuted)")
        } catch (t: Throwable) {
            Log.w(TAG, "Failed to restore local STREAM_MUSIC volume", t)
        }
    }

    private fun applySilent(am: AudioManager) {
        val curVol = am.getStreamVolume(AudioManager.STREAM_MUSIC)
        val alreadyMuted = am.isStreamMute(AudioManager.STREAM_MUSIC)
        if (alreadyMuted && curVol == 0) return

        suppressBroadcastUntilMs = android.os.SystemClock.elapsedRealtime() + 500L
        try {
            am.adjustStreamVolume(AudioManager.STREAM_MUSIC, AudioManager.ADJUST_MUTE, 0)
            if (am.getStreamVolume(AudioManager.STREAM_MUSIC) > 0) {
                am.setStreamVolume(AudioManager.STREAM_MUSIC, 0, 0)
            }
        } catch (t: Throwable) {
            Log.w(TAG, "Failed to mute local STREAM_MUSIC", t)
        }
    }
}
