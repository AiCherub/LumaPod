// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.engine

import android.net.LocalSocket
import android.net.LocalSocketAddress
import android.util.Base64
import android.util.Log
import com.lumapod.model.EngineSnapshot
import com.lumapod.model.LightMode
import com.lumapod.model.Preset
import com.lumapod.model.parsePresetsJson
import com.lumapod.model.parseSnapshotJson
import org.json.JSONArray
import org.json.JSONObject
import java.io.BufferedReader
import java.io.IOException
import java.io.InputStreamReader
import java.nio.charset.StandardCharsets
import java.util.concurrent.Executors
import java.util.concurrent.ScheduledFuture
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicBoolean
import java.util.concurrent.atomic.AtomicInteger

data class MagiskStateUpdate(
    val snapshot: EngineSnapshot,
    val presets: List<Preset>,
    val route: String,
    val frames: Long,
    val signalFrames: Long,
    val audioError: String,
    val volumeLinked: Boolean,
    val systemVolume: Int,
    val screenSamples: Long,
    val screenError: String,
    val commandError: String,
    val logs: String?
)

/**
 * IPC client for the root Magisk daemon (`lumapodd`) over the abstract Unix socket
 * `@local.lumapod.control`. Every connection verifies that the peer UID is 0 (root).
 */
class MagiskDaemonBridge(
    private val listener: Listener
) {
    interface Listener {
        fun onMagiskState(update: MagiskStateUpdate)
        fun onMagiskDisconnected(consecutiveFailures: Int)
    }

    companion object {
        private const val TAG = "MagiskDaemonBridge"
        const val SOCKET_NAME = "local.lumapod.control"
        private const val POLL_IDLE_MS = 1100L
        private const val POLL_FAST_MS = 280L
        private const val SOCKET_TIMEOUT_MS = 4500

        /**
         * Fast one-shot probe to check whether `lumapodd` is running and accepts this app's UID.
         */
        fun probe(timeoutMs: Int = 1200): MagiskStateUpdate? {
            return try {
                val resp = exchange(JSONObject().put("action", "snapshot"), timeoutMs)
                parseUpdate(resp, includeLogs = false)
            } catch (t: Throwable) {
                Log.d(TAG, "Magisk daemon probe unavailable: ${t.message}")
                null
            }
        }

        @Throws(IOException::class)
        private fun exchange(payload: JSONObject, timeoutMs: Int): JSONObject {
            LocalSocket().use { socket ->
                socket.connect(LocalSocketAddress(SOCKET_NAME))
                socket.soTimeout = timeoutMs
                if (socket.peerCredentials.uid != 0) {
                    throw IOException("Untrusted daemon peer UID")
                }
                val bytes = (payload.toString() + "\n").toByteArray(StandardCharsets.UTF_8)
                val out = socket.outputStream
                out.write(bytes)
                out.flush()

                val reader = BufferedReader(InputStreamReader(socket.inputStream, StandardCharsets.UTF_8))
                val line = reader.readLine() ?: throw IOException("Empty reply from Magisk daemon")
                return try {
                    JSONObject(line)
                } catch (t: Throwable) {
                    throw IOException("Malformed reply from Magisk daemon", t)
                }
            }
        }

        private fun parseUpdate(obj: JSONObject, includeLogs: Boolean): MagiskStateUpdate {
            return MagiskStateUpdate(
                snapshot = parseSnapshotJson(obj),
                presets = parsePresetsJson(obj.optJSONArray("presets")),
                route = obj.optString("route"),
                frames = obj.optLong("frames"),
                signalFrames = obj.optLong("signalFrames"),
                audioError = obj.optString("audioError"),
                volumeLinked = obj.optBoolean("volumeLinked", false),
                systemVolume = obj.optInt("systemVolume", -1),
                screenSamples = obj.optLong("screenSamples"),
                screenError = obj.optString("screenError"),
                commandError = obj.optString("commandError"),
                logs = if (includeLogs) obj.optString("logs") else null
            )
        }
    }

    private val executor = Executors.newSingleThreadScheduledExecutor { r ->
        Thread(r, "lumapod-magisk-ipc").apply { isDaemon = true }
    }
    private val closed = AtomicBoolean(false)
    private val foregroundActive = AtomicBoolean(false)
    private val consecutiveFailures = AtomicInteger(0)
    @Volatile
    private var scheduledPoll: ScheduledFuture<*>? = null

    fun setForegroundActive(active: Boolean) {
        if (closed.get()) return
        val changed = foregroundActive.getAndSet(active) != active
        if (active) {
            if (changed) {
                requestSnapshot()
            } else {
                scheduleNextPoll(POLL_IDLE_MS)
            }
        } else {
            cancelScheduledPoll()
        }
    }

    fun close() {
        if (!closed.compareAndSet(false, true)) return
        foregroundActive.set(false)
        cancelScheduledPoll()
        executor.shutdownNow()
    }

    fun requestSnapshot() = enqueue(JSONObject().put("action", "snapshot"), isPoll = true)
    fun refresh() = enqueue(JSONObject().put("action", "refresh"))
    fun connect(deviceId: String) = enqueue(JSONObject().put("action", "connect").put("id", deviceId))
    fun disconnect() = enqueue(JSONObject().put("action", "disconnect"))
    fun resume() = enqueue(JSONObject().put("action", "resume"))

    fun addManualDevice(host: String, name: String, port: Int, password: String) = enqueue(
        JSONObject()
            .put("action", "addManual")
            .put("host", host.trim())
            .put("name", name.trim())
            .put("port", port)
            .put("password", password)
    )

    fun removeManualDevice(deviceId: String) = enqueue(
        JSONObject().put("action", "removeManual").put("id", deviceId)
    )

    fun setVolume(percent: Double) = enqueue(
        JSONObject().put("action", "volume").put("value", percent.coerceIn(0.0, 100.0))
    )

    fun submitPin(code: String) = enqueue(
        JSONObject().put("action", "pin").put("text", code.trim())
    )

    fun submitPassword(deviceId: String, targetId: String, password: String) = enqueue(
        JSONObject()
            .put("action", "password")
            .put("id", deviceId)
            .put("target", targetId)
            .put("password", password)
            .put("text", password)
    )

    fun cancelPairing() = enqueue(JSONObject().put("action", "cancelPairing"))

    fun setLightMode(mode: LightMode) = enqueue(
        JSONObject().put("action", "lightMode").put("mode", mode.wire)
    )

    fun selectPreset(presetId: String) = enqueue(
        JSONObject().put("action", "preset").put("presetId", presetId)
    )

    fun setCustomColors(colors: List<String>) {
        if (colors.size != 3) return
        val arr = JSONArray().apply { colors.forEach { put(it) } }
        enqueue(JSONObject().put("action", "customColors").put("colors", arr))
    }

    fun setCustomColorAt(index: Int, hex: String) = enqueue(
        JSONObject().put("action", "customColorAt").put("index", index).put("text", hex)
    )

    fun importCustomImage(name: String, imageBytes: ByteArray) = enqueue(
        JSONObject()
            .put("action", "importImageBytes")
            .put("name", name)
            .put("imageData", Base64.encodeToString(imageBytes, Base64.NO_WRAP)),
        timeoutMs = 8000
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
        enqueue(obj)
    }

    fun clearMediaTrack() = enqueue(JSONObject().put("action", "clearMedia"))

    fun setAutoConnectLast(enabled: Boolean) = enqueue(
        JSONObject().put("action", "autoConnectLast").put("enabled", enabled)
    )

    fun setStutterNotify(enabled: Boolean) = enqueue(
        JSONObject().put("action", "stutterNotify").put("enabled", enabled)
    )

    fun setLatency(mode: String, latencyMs: Int = 0) = enqueue(
        JSONObject()
            .put("action", "setLatency")
            .put("latencyMode", mode)
            .apply { if (latencyMs > 0) put("latencyMs", latencyMs) }
    )

    fun observeBonjour(records: JSONArray) = enqueue(
        JSONObject().put("action", "observeBonjour").put("records", records)
    )

    fun readLogs(maxLines: Int = 140) = enqueue(
        JSONObject().put("action", "readLogs").put("maxLines", maxLines),
        includeLogs = true
    )

    fun setLocale(localeTag: String) = enqueue(
        JSONObject().put("action", "setLocale").put("text", localeTag)
    )

    private fun enqueue(
        payload: JSONObject,
        isPoll: Boolean = false,
        includeLogs: Boolean = false,
        timeoutMs: Int = SOCKET_TIMEOUT_MS
    ) {
        if (closed.get()) return
        try {
            executor.execute {
                if (closed.get()) return@execute
                cancelScheduledPoll()
                try {
                    val reply = exchange(payload, timeoutMs)
                    consecutiveFailures.set(0)
                    val update = parseUpdate(reply, includeLogs = includeLogs)
                    listener.onMagiskState(update)
                    if (foregroundActive.get()) {
                        scheduleNextPoll(if (isPoll) POLL_IDLE_MS else POLL_FAST_MS)
                    }
                } catch (t: Throwable) {
                    val count = consecutiveFailures.incrementAndGet()
                    Log.w(TAG, "Magisk IPC failed (action=${payload.optString("action")}, failures=$count): ${t.message}")
                    listener.onMagiskDisconnected(count)
                    if (foregroundActive.get()) {
                        scheduleNextPoll(1500L)
                    }
                }
            }
        } catch (_: Throwable) {
        }
    }

    private fun scheduleNextPoll(delayMs: Long) {
        if (closed.get() || !foregroundActive.get()) return
        cancelScheduledPoll()
        try {
            scheduledPoll = executor.schedule({
                if (!closed.get() && foregroundActive.get()) {
                    requestSnapshot()
                }
            }, delayMs, TimeUnit.MILLISECONDS)
        } catch (_: Throwable) {
        }
    }

    private fun cancelScheduledPoll() {
        scheduledPoll?.cancel(false)
        scheduledPoll = null
    }
}
