// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod

import android.app.Application
import android.app.NotificationChannel
import android.app.NotificationManager
import android.content.Context
import com.lumapod.i18n.LumaLocale
import com.lumapod.media.LocalSpeakerMuteGuard
import com.lumapod.model.ThemeMode

class LumaApplication : Application() {

    companion object {
        const val CHANNEL_STREAM = "lumapod_stream"
        const val CHANNEL_CAPTURE = "lumapod_capture"
        const val CHANNEL_STUTTER = "lumapod_stutter"
        const val PREFS_UI = "lumapod_ui_prefs"
        const val KEY_THEME_MODE = "theme_mode"
        const val KEY_DYNAMIC_COLOR = "dynamic_color"
        const val KEY_VOLUME_KEY_HIJACK = "volume_key_hijack"
    }

    override fun attachBaseContext(base: Context) {
        super.attachBaseContext(LumaLocale.wrap(base))
    }

    override fun onCreate() {
        super.onCreate()
        LocalSpeakerMuteGuard.restore(this)
        createNotificationChannels()
    }

    fun createNotificationChannels(context: Context = this) {
        val localized = LumaLocale.localizedContext(context)
        val manager = getSystemService(NotificationManager::class.java) ?: return
        val channel = NotificationChannel(
            CHANNEL_STREAM,
            localized.getString(R.string.notif_channel_stream),
            NotificationManager.IMPORTANCE_LOW
        ).apply {
            description = localized.getString(R.string.notif_channel_stream_desc)
            setShowBadge(false)
        }
        manager.createNotificationChannel(channel)
        manager.createNotificationChannel(
            NotificationChannel(
                CHANNEL_CAPTURE,
                localized.getString(R.string.notif_channel_capture),
                NotificationManager.IMPORTANCE_HIGH
            ).apply { setShowBadge(false) }
        )
        manager.createNotificationChannel(
            NotificationChannel(
                CHANNEL_STUTTER,
                localized.getString(R.string.notif_channel_stutter),
                NotificationManager.IMPORTANCE_HIGH
            ).apply {
                description = localized.getString(R.string.notif_channel_stutter_desc)
                setShowBadge(false)
            }
        )
    }

    fun loadThemeMode(): ThemeMode {
        val prefs = getSharedPreferences(PREFS_UI, MODE_PRIVATE)
        return when (prefs.getString(KEY_THEME_MODE, ThemeMode.SYSTEM.name)) {
            ThemeMode.DARK.name -> ThemeMode.DARK
            ThemeMode.LIGHT.name -> ThemeMode.LIGHT
            else -> ThemeMode.SYSTEM
        }
    }

    fun saveThemeMode(mode: ThemeMode) {
        getSharedPreferences(PREFS_UI, MODE_PRIVATE)
            .edit()
            .putString(KEY_THEME_MODE, mode.name)
            .apply()
    }

    fun loadDynamicColor(): Boolean {
        val prefs = getSharedPreferences(PREFS_UI, MODE_PRIVATE)
        return prefs.getBoolean(KEY_DYNAMIC_COLOR, true)
    }

    fun saveDynamicColor(enabled: Boolean) {
        getSharedPreferences(PREFS_UI, MODE_PRIVATE)
            .edit()
            .putBoolean(KEY_DYNAMIC_COLOR, enabled)
            .apply()
    }

    fun loadVolumeKeyHijack(): Boolean {
        val prefs = getSharedPreferences(PREFS_UI, MODE_PRIVATE)
        return prefs.getBoolean(KEY_VOLUME_KEY_HIJACK, false)
    }

    fun saveVolumeKeyHijack(enabled: Boolean) {
        getSharedPreferences(PREFS_UI, MODE_PRIVATE)
            .edit()
            .putBoolean(KEY_VOLUME_KEY_HIJACK, enabled)
            .apply()
    }
}
