// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.model

import android.graphics.Color
import androidx.annotation.StringRes
import com.lumapod.R
import com.lumapod.i18n.AppLanguage
import org.json.JSONArray
import org.json.JSONObject

enum class ThemeMode(@StringRes val labelRes: Int) {
    SYSTEM(R.string.theme_system),
    DARK(R.string.theme_dark),
    LIGHT(R.string.theme_light)
}

enum class BackendMode {
    DETECTING,
    MAGISK,
    EMBEDDED
}

enum class LatencyPreset(
    val wire: String,
    val defaultMs: Int,
    @StringRes val labelRes: Int,
    @StringRes val descRes: Int
) {
    LOW("low", 200, R.string.audio_latency_low_title, R.string.audio_latency_low_desc),
    BALANCED("balanced", 500, R.string.audio_latency_balanced_title, R.string.audio_latency_balanced_desc),
    STANDARD("standard", 1500, R.string.audio_latency_standard_title, R.string.audio_latency_standard_desc),
    STABLE("stable", 2000, R.string.audio_latency_stable_title, R.string.audio_latency_stable_desc),
    CUSTOM("custom", 700, R.string.audio_latency_custom_title, R.string.audio_latency_custom_desc);

    companion object {
        const val MIN_MS = 20
        const val MAX_MS = 2000

        fun fromWire(value: String?): LatencyPreset =
            entries.firstOrNull { it.wire == value } ?: LOW

        fun formatMs(ms: Int): String {
            val safe = if (ms <= 0) LOW.defaultMs else ms
            return when {
                safe >= 1000 && safe % 1000 == 0 -> "${safe / 1000} s"
                safe > 1000 -> String.format(java.util.Locale.US, "%.1f s", safe / 1000.0)
                else -> "$safe ms"
            }
        }
    }
}

enum class LightMode(
    val wire: String,
    @StringRes val labelRes: Int,
    @StringRes val shortLabelRes: Int
) {
    ALBUM("album", R.string.light_mode_album, R.string.light_mode_album_short),
    SCREEN("screen", R.string.light_mode_screen, R.string.light_mode_screen_short),
    PRESET("preset", R.string.light_mode_preset, R.string.light_mode_preset_short),
    CUSTOM_COLOR("custom_color", R.string.light_mode_custom_color, R.string.light_mode_custom_color_short),
    CUSTOM_IMAGE("custom_image", R.string.light_mode_custom_image, R.string.light_mode_custom_image_short),
    OFF("off", R.string.light_mode_off, R.string.light_mode_off_short);

    companion object {
        fun fromWire(value: String?): LightMode =
            entries.firstOrNull { it.wire == value } ?: ALBUM
    }
}

data class DeviceView(
    val id: String,
    val name: String,
    val host: String = "",
    val port: Int = 7000,
    val model: String = "HomePod",
    val firmware: String = "",
    val online: Boolean = true,
    val manual: Boolean = false,
    val glow: Boolean = true,
    val stereo: Boolean = false,
    val connected: Boolean = false,
    val connecting: Boolean = false,
    val volume: Double = 80.0
) {
    val displayName: String
        get() = name.ifBlank { host.ifBlank { "HomePod" } }
}

data class TrackInfo(
    val title: String = "",
    val artist: String = "",
    val album: String = "",
    val source: String = "",
    val hasArtwork: Boolean = false,
    val colors: List<String> = emptyList()
)

data class PairingPrompt(
    val kind: String, // "pin" or "password"
    val deviceName: String,
    val deviceId: String,
    val targetId: String
)

data class Preset(
    val id: String,
    val name: String,
    val colors: List<String>
)

data class EngineSnapshot(
    val phase: String = "idle",
    val connected: Boolean = false,
    val busy: Boolean = false,
    val reconnecting: Boolean = false,
    val takenOver: Boolean = false,
    val activeDeviceId: String = "",
    val activeDeviceName: String = "",
    val activeVolume: Double = 80.0,
    val lastConnectedId: String = "",
    val autoConnectLast: Boolean = true,
    val autoConnectWaiting: Boolean = false,
    val muteLocalOnConnect: Boolean = false,
    val localMuted: Boolean = false,
    val captureRunning: Boolean = false,
    val captureName: String = "",
    val captureError: String = "",
    val latencyMode: LatencyPreset = LatencyPreset.LOW,
    val latencyMs: Int = LatencyPreset.LOW.defaultMs,
    val latencyCustomMs: Int = LatencyPreset.CUSTOM.defaultMs,
    val receiverLatencyMs: Int = 0,
    val stutterNotify: Boolean = true,
    val stutterAlertSeq: Long = 0L,
    val devices: List<DeviceView> = emptyList(),
    val lightMode: LightMode = LightMode.ALBUM,
    val screenBeforeOff: Boolean = false,
    val screenColors: List<String>? = null,
    val presetId: String = "aurora",
    val colors: List<String> = DEFAULT_COLORS,
    val customImageName: String = "",
    val customImageColors: List<String> = emptyList(),
    val hasCustomImage: Boolean = false,
    val track: TrackInfo? = null,
    val pairing: PairingPrompt? = null,
    val error: String = "",
    val errorKey: String = "",
    val errorArgs: List<String> = emptyList()
) {
    val isLit: Boolean get() = lightMode != LightMode.OFF

    fun previewHexColors(): List<String> {
        return when (lightMode) {
            LightMode.OFF -> colors
            LightMode.SCREEN -> screenColors?.takeIf { it.size == 3 } ?: colors
            LightMode.ALBUM -> when {
                track?.hasArtwork == true && track.colors.size == 3 -> track.colors
                screenColors?.size == 3 -> screenColors
                else -> colors
            }
            LightMode.CUSTOM_IMAGE -> customImageColors.takeIf { it.size == 3 && it.all { c -> c.isNotBlank() } } ?: colors
            LightMode.PRESET, LightMode.CUSTOM_COLOR -> colors
        }.let { if (it.size == 3) it else DEFAULT_COLORS }
    }
}

data class LumaUiState(
    val backendMode: BackendMode = BackendMode.DETECTING,
    val engineReady: Boolean = false,
    val engineError: String = "",
    val snapshot: EngineSnapshot = EngineSnapshot(),
    val presets: List<Preset> = DEFAULT_PRESETS,
    val audioCaptureActive: Boolean = false,
    val screenCaptureActive: Boolean = false,
    val audioCaptureError: String = "",
    val magiskRoute: String = "",
    val magiskVolumeLinked: Boolean = false,
    val magiskSystemVolume: Int = -1,
    val magiskScreenError: String = "",
    val hasMediaProjection: Boolean = false,
    val notificationAccessGranted: Boolean = false,
    val volumeKeyHijackEnabled: Boolean = false,
    val volumeKeyServiceEnabled: Boolean = false,
    val pcmFrames: Long = 0L,
    val signalFrames: Long = 0L,
    val screenSamples: Long = 0L,
    val diagnosticLogs: String = "",
    val themeMode: ThemeMode = ThemeMode.SYSTEM,
    val dynamicColor: Boolean = true,
    val appLanguage: AppLanguage = AppLanguage.SYSTEM
)

val DEFAULT_COLORS = listOf("#9A75FF", "#E98BDD", "#6FBBFF")

val CURATED_SWATCHES = listOf(
    "#FF424E", "#FF8366", "#FFBB59", "#FFF28F",
    "#9ADA54", "#25D895", "#3DDCDD", "#59ACFF",
    "#3E68EE", "#7254E4", "#9A75FF", "#D16CEA",
    "#EF62AE", "#FFBDDD", "#FFE6BF", "#F3FAFF"
)

val DEFAULT_PRESETS = listOf(
    Preset("aurora", "Aurora", listOf("#9A75FF", "#E98BDD", "#6FBBFF")),
    Preset("tide", "Tide", listOf("#278DDA", "#5FE6DA", "#4068D6")),
    Preset("sunset", "Sunset", listOf("#F47C60", "#FFC26E", "#D65085")),
    Preset("tundra", "Tundra", listOf("#62DAA5", "#CEDF85", "#419B7D")),
    Preset("cream", "Cream", listOf("#FFF0D4", "#FFFAEE", "#E8BE8A")),
    Preset("amber", "Amber", listOf("#FF9F39", "#FFD677", "#C5652D")),
    Preset("crimson", "Crimson", listOf("#DA3250", "#FF8E5D", "#872454")),
    Preset("sakura", "Sakura", listOf("#E684B0", "#FFD5EC", "#A95D9D")),
    Preset("yuzu", "Yuzu", listOf("#C5DA4E", "#FFF0A0", "#77AD49")),
    Preset("pine", "Pine", listOf("#16745E", "#5CC785", "#83B765")),
    Preset("mint", "Mint", listOf("#31C9B2", "#A2F3D0", "#498C9F")),
    Preset("frost", "Frost", listOf("#8CCBFF", "#DFF7FF", "#637FD4")),
    Preset("blues", "Blues", listOf("#3959D5", "#6D88FB", "#332B80")),
    Preset("berry", "Berry", listOf("#A542B2", "#F5529A", "#492B7D")),
    Preset("neon", "Neon", listOf("#F641B1", "#665EFF", "#2FE2F2")),
    Preset("mist", "Mist", listOf("#8C9EB8", "#D8E6F1", "#C7C0D9"))
)

fun parseHexColorInt(hex: String, fallback: Int = 0xFF9A75FF.toInt()): Int {
    return try {
        val clean = hex.trim().let { if (it.startsWith("#")) it else "#$it" }
        Color.parseColor(clean)
    } catch (_: Throwable) {
        fallback
    }
}

fun formatHexColor(colorInt: Int): String = String.format("#%06X", colorInt and 0xFFFFFF)

fun parseColorList(arr: JSONArray?): List<String> {
    if (arr == null || arr.length() != 3) return emptyList()
    val out = ArrayList<String>(3)
    for (i in 0 until 3) {
        val s = arr.optString(i).trim()
        if (s.isEmpty()) return emptyList()
        out.add(s)
    }
    return out
}

fun parseSnapshotJson(obj: JSONObject?): EngineSnapshot {
    if (obj == null) return EngineSnapshot()

    val devicesArr = obj.optJSONArray("devices")
    val devices = ArrayList<DeviceView>(devicesArr?.length() ?: 0)
    if (devicesArr != null) {
        for (i in 0 until devicesArr.length()) {
            val d = devicesArr.optJSONObject(i) ?: continue
            devices.add(
                DeviceView(
                    id = d.optString("id"),
                    name = d.optString("name"),
                    host = d.optString("host"),
                    port = d.optInt("port", 7000),
                    model = d.optString("model", "HomePod"),
                    firmware = d.optString("firmware"),
                    online = d.optBoolean("online", true),
                    manual = d.optBoolean("manual", false),
                    glow = d.optBoolean("glow", true),
                    stereo = d.optBoolean("stereo", false),
                    connected = d.optBoolean("connected", false),
                    connecting = d.optBoolean("connecting", false),
                    volume = d.optDouble("volume", 80.0)
                )
            )
        }
    }

    val trackObj = obj.optJSONObject("track")
    val track = trackObj?.let {
        TrackInfo(
            title = it.optString("title"),
            artist = it.optString("artist"),
            album = it.optString("album"),
            source = it.optString("source"),
            hasArtwork = it.optBoolean("hasArtwork", false),
            colors = parseColorList(it.optJSONArray("colors"))
        )
    }

    val pairingObj = obj.optJSONObject("pairing")
    val pairing = pairingObj?.let {
        PairingPrompt(
            kind = it.optString("kind"),
            deviceName = it.optString("deviceName"),
            deviceId = it.optString("deviceId"),
            targetId = it.optString("targetId")
        )
    }

    val colors = parseColorList(obj.optJSONArray("colors")).ifEmpty { DEFAULT_COLORS }
    val screenColors = parseColorList(obj.optJSONArray("screenColors")).takeIf { it.size == 3 }
    val customImgColors = parseColorList(obj.optJSONArray("customImageColors"))

    val errorArgsArr = obj.optJSONArray("errorArgs")
    val errorArgs = if (errorArgsArr != null && errorArgsArr.length() > 0) {
        List(errorArgsArr.length()) { errorArgsArr.optString(it) }
    } else {
        emptyList()
    }

    return EngineSnapshot(
        phase = obj.optString("phase", "idle"),
        connected = obj.optBoolean("connected", false),
        busy = obj.optBoolean("busy", false),
        reconnecting = obj.optBoolean("reconnecting", false),
        takenOver = obj.optBoolean("takenOver", false),
        activeDeviceId = obj.optString("activeDeviceId"),
        activeDeviceName = obj.optString("activeDeviceName"),
        activeVolume = obj.optDouble("activeVolume", 80.0),
        lastConnectedId = obj.optString("lastConnectedId"),
        autoConnectLast = obj.optBoolean("autoConnectLast", true),
        autoConnectWaiting = obj.optBoolean("autoConnectWaiting", false),
        muteLocalOnConnect = obj.optBoolean("muteLocalOnConnect", false),
        localMuted = obj.optBoolean("localMuted", false),
        captureRunning = obj.optBoolean("captureRunning", false),
        captureName = obj.optString("captureName"),
        captureError = obj.optString("captureError"),
        latencyMode = LatencyPreset.fromWire(obj.optString("latencyMode")),
        latencyMs = obj.optInt("latencyMs", LatencyPreset.LOW.defaultMs).coerceIn(LatencyPreset.MIN_MS, LatencyPreset.MAX_MS),
        latencyCustomMs = obj.optInt("latencyCustomMs", LatencyPreset.CUSTOM.defaultMs).coerceIn(LatencyPreset.MIN_MS, LatencyPreset.MAX_MS),
        receiverLatencyMs = obj.optInt("receiverLatencyMs", 0).coerceAtLeast(0),
        stutterNotify = obj.optBoolean("stutterNotify", true),
        stutterAlertSeq = obj.optLong("stutterAlertSeq", 0L),
        devices = devices,
        lightMode = LightMode.fromWire(obj.optString("lightMode")),
        screenBeforeOff = obj.optBoolean("screenBeforeOff", false),
        screenColors = screenColors,
        presetId = obj.optString("presetId", "aurora"),
        colors = colors,
        customImageName = obj.optString("customImageName"),
        customImageColors = customImgColors,
        hasCustomImage = obj.optBoolean("hasCustomImage", false),
        track = track,
        pairing = pairing,
        error = obj.optString("error"),
        errorKey = obj.optString("errorKey"),
        errorArgs = errorArgs
    )
}

fun parsePresetsJson(arr: JSONArray?): List<Preset> {
    if (arr == null || arr.length() == 0) return DEFAULT_PRESETS
    val out = ArrayList<Preset>(arr.length())
    for (i in 0 until arr.length()) {
        val p = arr.optJSONObject(i) ?: continue
        val colors = parseColorList(p.optJSONArray("colors")).ifEmpty { DEFAULT_COLORS }
        out.add(Preset(id = p.optString("id"), name = p.optString("name"), colors = colors))
    }
    return out.ifEmpty { DEFAULT_PRESETS }
}
