// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.i18n

import android.app.LocaleManager
import android.content.Context
import android.content.res.Configuration
import android.content.res.Resources
import android.os.Build
import android.os.LocaleList
import androidx.annotation.StringRes
import com.lumapod.LumaApplication
import com.lumapod.R
import com.lumapod.model.DeviceView
import com.lumapod.model.EngineSnapshot
import com.lumapod.model.Preset
import java.util.Locale

enum class AppLanguage(val tag: String, val nativeLabel: String?) {
    SYSTEM("", null),
    ZH_HANS("zh-Hans", "简体中文"),
    ZH_HANT("zh-Hant", "繁體中文"),
    JA("ja", "日本語"),
    KO("ko", "한국어"),
    EN("en", "English");

    companion object {
        fun fromTag(tag: String?): AppLanguage {
            val raw = tag?.trim().orEmpty()
            if (raw.isEmpty()) return SYSTEM
            return when (LumaLocale.normalizeTag(raw)) {
                "zh-Hans" -> ZH_HANS
                "zh-Hant" -> ZH_HANT
                "ja" -> JA
                "ko" -> KO
                else -> EN
            }
        }

        fun fromLocale(locale: Locale?): AppLanguage {
            if (locale == null) return SYSTEM
            return fromTag(locale.toLanguageTag())
        }
    }
}

object LumaLocale {
    const val KEY_APP_LANGUAGE = "app_language"

    fun normalizeTag(rawTag: String?): String {
        val raw = rawTag?.trim().orEmpty()
        if (raw.isEmpty()) return "en"
        val clean = raw.substringBefore('.').substringBefore('@').replace('_', '-').lowercase(Locale.ROOT)
        val parts = clean.split('-').filter { it.isNotEmpty() }
        if (parts.isEmpty()) return "en"
        return when (parts[0]) {
            "zh" -> {
                val isHant = parts.drop(1).any { it == "hant" || it == "tw" || it == "hk" || it == "mo" }
                if (isHant) "zh-Hant" else "zh-Hans"
            }
            "ja", "jp" -> "ja"
            "ko", "kr" -> "ko"
            "en" -> "en"
            else -> "en"
        }
    }

    fun normalizeLocale(locale: Locale?): String {
        if (locale == null) return "en"
        val lang = locale.language.lowercase(Locale.ROOT)
        return when (lang) {
            "zh" -> {
                val script = locale.script
                val country = locale.country.uppercase(Locale.ROOT)
                val isHant = script.equals("Hant", ignoreCase = true) ||
                    country == "TW" || country == "HK" || country == "MO"
                if (isHant) "zh-Hant" else "zh-Hans"
            }
            "ja" -> "ja"
            "ko" -> "ko"
            "en" -> "en"
            else -> "en"
        }
    }

    fun loadAppLanguage(context: Context): AppLanguage {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            val manager = context.getSystemService(LocaleManager::class.java)
            val locales = manager?.applicationLocales
            if (locales != null && !locales.isEmpty) {
                return AppLanguage.fromLocale(locales.get(0))
            }
            return AppLanguage.SYSTEM
        }
        val prefs = context.getSharedPreferences(LumaApplication.PREFS_UI, Context.MODE_PRIVATE)
        return AppLanguage.fromTag(prefs.getString(KEY_APP_LANGUAGE, ""))
    }

    /**
     * Persists and applies [language]. Returns true if the caller Activity should call `recreate()`
     * (on Android 9-12; Android 13+ LocaleManager recreates activities automatically).
     */
    fun applyAppLanguage(context: Context, language: AppLanguage): Boolean {
        val prefs = context.applicationContext.getSharedPreferences(LumaApplication.PREFS_UI, Context.MODE_PRIVATE)
        prefs.edit().putString(KEY_APP_LANGUAGE, language.tag).apply()

        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            val manager = context.getSystemService(LocaleManager::class.java)
            if (manager != null) {
                val list = if (language == AppLanguage.SYSTEM) {
                    LocaleList.getEmptyLocaleList()
                } else {
                    LocaleList.forLanguageTags(language.tag)
                }
                manager.applicationLocales = list
                return false
            }
        }
        return true
    }

    fun wrap(base: Context): Context {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            return base
        }
        val prefs = base.getSharedPreferences(LumaApplication.PREFS_UI, Context.MODE_PRIVATE)
        val lang = AppLanguage.fromTag(prefs.getString(KEY_APP_LANGUAGE, ""))
        if (lang == AppLanguage.SYSTEM) {
            return base
        }
        val locale = Locale.forLanguageTag(lang.tag)
        val config = Configuration(base.resources.configuration)
        config.setLocale(locale)
        config.setLocales(LocaleList(locale))
        return base.createConfigurationContext(config)
    }

    fun localizedContext(context: Context): Context = wrap(context)

    fun resolveEffectiveTag(context: Context): String {
        val selected = loadAppLanguage(context)
        if (selected != AppLanguage.SYSTEM) {
            return selected.tag
        }
        val sysLocales = Resources.getSystem().configuration.locales
        val primary = if (!sysLocales.isEmpty) sysLocales.get(0) else Locale.getDefault()
        return normalizeLocale(primary)
    }

    /** Returns "" when following system (for Magisk daemon), or explicit tag when overridden. */
    fun magiskLocaleArg(context: Context): String = loadAppLanguage(context).tag

    @StringRes
    fun presetNameRes(presetId: String): Int? = when (presetId) {
        "aurora" -> R.string.preset_aurora
        "tide" -> R.string.preset_tide
        "sunset" -> R.string.preset_sunset
        "tundra" -> R.string.preset_tundra
        "cream" -> R.string.preset_cream
        "amber" -> R.string.preset_amber
        "crimson" -> R.string.preset_crimson
        "sakura" -> R.string.preset_sakura
        "yuzu" -> R.string.preset_yuzu
        "pine" -> R.string.preset_pine
        "mint" -> R.string.preset_mint
        "frost" -> R.string.preset_frost
        "blues" -> R.string.preset_blues
        "berry" -> R.string.preset_berry
        "neon" -> R.string.preset_neon
        "mist" -> R.string.preset_mist
        else -> null
    }

    fun presetDisplayName(context: Context, preset: Preset): String {
        val res = presetNameRes(preset.id)
        return if (res != null) context.getString(res) else preset.name
    }

    fun isManualModelPlaceholder(model: String): Boolean {
        val trimmed = model.trim()
        if (trimmed.isEmpty()) return true
        return trimmed.equals("HomePod (Manual)", ignoreCase = true) ||
            trimmed == "HomePod (手动)" ||
            trimmed == "HomePod (手動)" ||
            trimmed == "HomePod (수동)"
    }

    fun deviceModelDisplay(context: Context, device: DeviceView): String {
        if (device.manual && isManualModelPlaceholder(device.model)) {
            return context.getString(R.string.device_model_manual)
        }
        return device.model.ifBlank { context.getString(R.string.device_default_name) }
    }

    fun resolveSnapshotError(context: Context, snapshot: EngineSnapshot): String {
        val arg0 = snapshot.errorArgs.firstOrNull().orEmpty()
        return when (snapshot.errorKey) {
            "deviceMissing" -> context.getString(R.string.engine_err_device_missing)
            "deviceOffline" -> if (arg0.isNotBlank()) {
                context.getString(R.string.engine_err_device_offline_named, arg0)
            } else {
                context.getString(R.string.engine_err_device_offline)
            }
            "stereoMembersOffline" -> context.getString(R.string.engine_err_stereo_offline)
            "passwordRejected" -> if (arg0.isNotBlank()) {
                context.getString(R.string.engine_err_password_rejected_named, arg0)
            } else {
                context.getString(R.string.engine_err_password_rejected)
            }
            "savePassword" -> context.getString(R.string.engine_err_save_password)
            "saveReceiver" -> context.getString(R.string.engine_err_save_receiver)
            "localReceiver" -> context.getString(R.string.engine_err_local_receiver)
            "fairPlay" -> context.getString(R.string.engine_err_fairplay)
            "endpointMoved" -> context.getString(R.string.engine_err_endpoint_moved)
            "sessionOpen" -> if (arg0.isNotBlank()) {
                context.getString(R.string.engine_err_session_open_named, arg0)
            } else {
                context.getString(R.string.engine_err_session_open)
            }
            "reconnectStopped" -> context.getString(R.string.engine_err_reconnect_stopped)
            "receiverMissing" -> context.getString(R.string.engine_err_receiver_missing)
            "deletePassword" -> context.getString(R.string.engine_err_delete_password)
            else -> snapshot.error
        }
    }
}
