// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.engine

import android.content.Context
import android.net.LocalSocket
import android.net.LocalSocketAddress
import android.os.Build
import android.util.Base64
import android.util.Log
import com.lumapod.R
import com.lumapod.i18n.LumaLocale
import com.lumapod.model.EngineSnapshot
import com.lumapod.model.LightMode
import com.lumapod.model.Preset
import com.lumapod.model.parsePresetsJson
import com.lumapod.model.parseSnapshotJson
import org.json.JSONArray
import org.json.JSONObject
import java.io.BufferedReader
import java.io.BufferedWriter
import java.io.File
import java.io.InputStreamReader
import java.io.OutputStreamWriter
import java.nio.charset.StandardCharsets
import java.util.concurrent.atomic.AtomicBoolean

class GoEngineBridge(
    private val context: Context,
    private val listener: Listener
) {
    interface Listener {
        fun onEngineReady(pcmSocketName: String, snapshot: EngineSnapshot, presets: List<Preset>)
        fun onSnapshot(snapshot: EngineSnapshot, pcmFrames: Long, signalFrames: Long, screenSamples: Long)
        fun onCommandError(message: String)
        fun onLogs(logs: String)
        fun onEngineExited(reason: String)
    }

    companion object {
        private const val TAG = "GoEngineBridge"
        private const val BINARY_NAME = "liblumapod_engine.so"

        internal fun dataDir(context: Context) = File(context.noBackupFilesDir, "core")

        // Read the controller's atomically saved settings, including on upgrades. Do not
        // mirror the switch in SharedPreferences or start the engine just to query it.
        internal fun hasBootTarget(dataDir: File): Boolean {
            val file = File(dataDir, "luma_config.json")
            if (!file.isFile) return false
            return try {
                val config = JSONObject(file.readText())
                config.opt("autoConnectLast") == true &&
                    !(config.opt("lastConnectedId") as? String).isNullOrBlank()
            } catch (_: java.io.IOException) {
                false
            } catch (_: org.json.JSONException) {
                false
            }
        }
    }

    private val running = AtomicBoolean(false)
    private val writeLock = Any()
    @Volatile private var process: Process? = null
    @Volatile private var writer: BufferedWriter? = null
    @Volatile private var pcmSocketName: String? = null

    fun start() {
        if (!running.compareAndSet(false, true)) return
        val thread = Thread(::runLoop, "lumapod-engine-io")
        thread.isDaemon = true
        thread.start()
    }

    fun stop() {
        if (!running.compareAndSet(true, false)) return
        try {
            sendCommand(JSONObject().put("action", "shutdown"))
        } catch (_: Throwable) {
        }
        synchronized(writeLock) {
            try { writer?.close() } catch (_: Throwable) {}
            writer = null
        }
        val proc = process
        process = null
        if (proc != null) {
            try {
                if (!proc.waitFor(800, java.util.concurrent.TimeUnit.MILLISECONDS)) {
                    proc.destroyForcibly()
                }
            } catch (_: Throwable) {
                proc.destroyForcibly()
            }
        }
    }

    fun openPcmSocket(): LocalSocket? {
        val name = pcmSocketName ?: return null
        return try {
            LocalSocket().apply {
                connect(LocalSocketAddress(name, LocalSocketAddress.Namespace.ABSTRACT))
            }
        } catch (t: Throwable) {
            Log.w(TAG, "Failed to connect PCM socket $name", t)
            null
        }
    }

    fun sendCommand(payload: JSONObject): Boolean {
        val line = payload.toString()
        synchronized(writeLock) {
            val w = writer ?: return false
            return try {
                w.write(line)
                w.newLine()
                w.flush()
                true
            } catch (t: Throwable) {
                Log.w(TAG, "sendCommand failed", t)
                false
            }
        }
    }

    fun requestSnapshot() = sendCommand(JSONObject().put("action", "snapshot"))
    fun refresh() = sendCommand(JSONObject().put("action", "refresh"))
    fun connect(deviceId: String) = sendCommand(JSONObject().put("action", "connect").put("id", deviceId))
    fun disconnect() = sendCommand(JSONObject().put("action", "disconnect"))
    fun resume() = sendCommand(JSONObject().put("action", "resume"))

    fun addManualDevice(host: String, name: String, port: Int, password: String) = sendCommand(
        JSONObject()
            .put("action", "addManual")
            .put("host", host.trim())
            .put("name", name.trim())
            .put("port", port)
            .put("password", password)
    )

    fun removeManualDevice(deviceId: String) = sendCommand(
        JSONObject().put("action", "removeManual").put("id", deviceId)
    )

    fun setVolume(percent: Double) = sendCommand(
        JSONObject().put("action", "volume").put("value", percent.coerceIn(0.0, 100.0))
    )

    fun submitPin(code: String) = sendCommand(
        JSONObject().put("action", "pin").put("text", code.trim())
    )

    fun submitPassword(deviceId: String, targetId: String, password: String) = sendCommand(
        JSONObject()
            .put("action", "password")
            .put("id", deviceId)
            .put("target", targetId)
            .put("password", password)
    )

    fun cancelPairing() = sendCommand(JSONObject().put("action", "cancelPairing"))

    fun setLightMode(mode: LightMode) = sendCommand(
        JSONObject().put("action", "lightMode").put("mode", mode.wire)
    )

    fun selectPreset(presetId: String) = sendCommand(
        JSONObject().put("action", "preset").put("presetId", presetId)
    )

    fun setCustomColors(colors: List<String>) {
        if (colors.size != 3) return
        val arr = JSONArray().apply { colors.forEach { put(it) } }
        sendCommand(JSONObject().put("action", "customColors").put("colors", arr))
    }

    fun setCustomColorAt(index: Int, hex: String) = sendCommand(
        JSONObject().put("action", "customColorAt").put("index", index).put("text", hex)
    )

    fun importCustomImage(name: String, imageBytes: ByteArray) = sendCommand(
        JSONObject()
            .put("action", "importImageBytes")
            .put("name", name)
            .put("imageData", Base64.encodeToString(imageBytes, Base64.NO_WRAP))
    )

    fun updateMediaTrack(
        title: String,
        artist: String,
        album: String,
        source: String,
        artworkBytes: ByteArray?
    ) {
        val obj = JSONObject()
            .put("action", "mediaTrack")
            .put("text", title)
            .put("artist", artist)
            .put("album", album)
            .put("source", source)
        if (artworkBytes != null && artworkBytes.isNotEmpty()) {
            obj.put("imageData", Base64.encodeToString(artworkBytes, Base64.NO_WRAP))
            obj.put("imageMime", "image/jpeg")
        }
        sendCommand(obj)
    }

    fun clearMediaTrack() = sendCommand(JSONObject().put("action", "clearMedia"))

    fun setAutoConnectLast(enabled: Boolean) = sendCommand(
        JSONObject().put("action", "autoConnectLast").put("enabled", enabled)
    )

    fun setStutterNotify(enabled: Boolean) = sendCommand(
        JSONObject().put("action", "stutterNotify").put("enabled", enabled)
    )

    fun setLatency(mode: String, latencyMs: Int = 0) = sendCommand(
        JSONObject()
            .put("action", "setLatency")
            .put("latencyMode", mode)
            .apply { if (latencyMs > 0) put("latencyMs", latencyMs) }
    )

    fun observeBonjour(records: JSONArray) = sendCommand(
        JSONObject().put("action", "observeBonjour").put("records", records)
    )

    fun sendScreenFrame(rgb24: ByteArray, fallback: Boolean) = sendCommand(
        JSONObject()
            .put("action", "screenFrame")
            .put("screenRgb", Base64.encodeToString(rgb24, Base64.NO_WRAP))
            .put("fallback", fallback)
    )

    fun readLogs(maxLines: Int = 120) = sendCommand(
        JSONObject().put("action", "readLogs").put("maxLines", maxLines)
    )

    fun setLocale(localeTag: String) = sendCommand(
        JSONObject().put("action", "setLocale").put("text", localeTag)
    )

    private fun localizedString(resId: Int, vararg args: Any): String =
        LumaLocale.localizedContext(context).getString(resId, *args)

    private fun runLoop() {
        val nativeDir = context.applicationInfo.nativeLibraryDir
        val binary = File(nativeDir, BINARY_NAME)
        if (!binary.exists()) {
            running.set(false)
            listener.onEngineExited(localizedString(R.string.msg_engine_missing, binary.absolutePath))
            return
        }

        val dataDir = dataDir(context).apply { mkdirs() }
        val senderName = buildSenderName()

        try {
            val pb = ProcessBuilder(binary.absolutePath)
            pb.directory(dataDir)
            pb.redirectErrorStream(false)
            val proc = pb.start()
            process = proc

            val stderrThread = Thread({
                try {
                    BufferedReader(InputStreamReader(proc.errorStream, StandardCharsets.UTF_8)).use { err ->
                        while (true) {
                            val line = err.readLine() ?: break
                            Log.d(TAG, line)
                        }
                    }
                } catch (_: Throwable) {
                }
            }, "lumapod-engine-stderr").apply { isDaemon = true; start() }

            val vaultHex = VaultKeyManager.loadOrCreateHex(context)
            val initCmd = JSONObject()
                .put("action", "init")
                .put("dataDir", dataDir.absolutePath)
                .put("senderName", senderName)
                .put("locale", LumaLocale.resolveEffectiveTag(context))
                .put("vaultKeyHex", vaultHex)
            // NSD and the notification listener may already be active during boot.
            // The engine requires init to be the first line on stdin.
            synchronized(writeLock) {
                writer = BufferedWriter(OutputStreamWriter(proc.outputStream, StandardCharsets.UTF_8))
                if (!sendCommand(initCmd)) {
                    throw IllegalStateException(localizedString(R.string.msg_engine_init_send_failed))
                }
            }

            BufferedReader(InputStreamReader(proc.inputStream, StandardCharsets.UTF_8)).use { stdout ->
                while (running.get()) {
                    val line = stdout.readLine() ?: break
                    if (line.isBlank()) continue
                    handleOutboundLine(line)
                }
            }

            val exitCode = try { proc.waitFor() } catch (_: Throwable) { -1 }
            stderrThread.join(200)
            if (running.getAndSet(false)) {
                listener.onEngineExited(localizedString(R.string.msg_engine_exited, exitCode))
            }
        } catch (t: Throwable) {
            Log.e(TAG, "Engine loop failed", t)
            if (running.getAndSet(false)) {
                listener.onEngineExited(
                    localizedString(R.string.msg_engine_start_failed, t.message ?: t.javaClass.simpleName)
                )
            }
        } finally {
            synchronized(writeLock) {
                try { writer?.close() } catch (_: Throwable) {}
                writer = null
            }
            pcmSocketName = null
        }
    }

    private fun handleOutboundLine(line: String) {
        val obj = try {
            JSONObject(line)
        } catch (t: Throwable) {
            Log.w(TAG, "Malformed JSON from engine", t)
            return
        }
        when (obj.optString("type")) {
            "ready" -> {
                val sock = obj.optString("pcmSocket")
                pcmSocketName = sock
                val snap = parseSnapshotJson(obj.optJSONObject("snapshot"))
                val presets = parsePresetsJson(obj.optJSONArray("presets"))
                listener.onEngineReady(sock, snap, presets)
            }
            "snapshot" -> {
                val snap = parseSnapshotJson(obj.optJSONObject("snapshot"))
                listener.onSnapshot(
                    snapshot = snap,
                    pcmFrames = obj.optLong("pcmFrames"),
                    signalFrames = obj.optLong("signalFrames"),
                    screenSamples = obj.optLong("screenSamples")
                )
            }
            "error" -> {
                val err = obj.optString("error")
                if (err.isNotBlank()) listener.onCommandError(err)
            }
            "logs" -> {
                listener.onLogs(obj.optString("logs"))
            }
        }
    }

    private fun buildSenderName(): String {
        val model = Build.MODEL?.trim().orEmpty()
        return if (model.isNotEmpty()) "LumaPod · $model" else "LumaPod · Android"
    }
}
