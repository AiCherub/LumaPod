// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.media

import android.annotation.SuppressLint
import android.content.Context
import android.graphics.PixelFormat
import android.hardware.display.DisplayManager
import android.hardware.display.VirtualDisplay
import android.media.AudioAttributes
import android.media.AudioFormat
import android.media.AudioPlaybackCaptureConfiguration
import android.media.AudioRecord
import android.media.Image
import android.media.ImageReader
import android.media.projection.MediaProjection
import android.net.LocalSocket
import android.os.Build
import android.os.Handler
import android.os.HandlerThread
import android.os.Process
import android.os.SystemClock
import android.util.Log
import android.view.Display
import android.view.WindowManager
import com.lumapod.R
import com.lumapod.i18n.LumaLocale
import java.io.OutputStream
import java.util.concurrent.atomic.AtomicBoolean
import java.util.concurrent.atomic.AtomicReference

/**
 * Captures system playback audio (48 kHz stereo PCM16) via non-root
 * AudioPlaybackCaptureConfiguration and maintains a lightweight 64x36
 * VirtualDisplay from the same MediaProjection session for Follow Screen /
 * Album fallback color sampling without requesting a second authorization.
 */
class AudioScreenCapturer(
    private val context: Context,
    private val openPcmSocket: () -> LocalSocket?,
    private val onScreenRgb: (rgb24: ByteArray, fallback: Boolean) -> Unit,
    private val onStateChanged: (audioActive: Boolean, screenActive: Boolean, error: String) -> Unit,
    private val onProjectionStopped: () -> Unit
) {
    enum class ScreenMode { NONE, SCREEN, FALLBACK }

    companion object {
        private const val TAG = "AudioScreenCapturer"
        private const val SAMPLE_RATE = 48000
        private const val FRAME_BYTES = 1920 // 480 stereo int16 frames = 10ms
        private const val SCREEN_W = 64
        private const val SCREEN_H = 36
        private const val SCREEN_INTERVAL_MS = 5000L
        private const val SETTLE_DELAY_MS = 550L
        private const val TARGET_SHORT_SIDE = 180f
    }

    private val running = AtomicBoolean(false)
    private val audioActive = AtomicBoolean(false)
    private val screenMode = AtomicReference(ScreenMode.NONE)
    private val sampleScheduled = AtomicBoolean(false)
    private val screenLock = Any()

    @Volatile private var projection: MediaProjection? = null
    @Volatile private var audioThread: Thread? = null
    @Volatile private var audioRecord: AudioRecord? = null
    @Volatile private var pcmSocket: LocalSocket? = null

    private var displayManager: DisplayManager? = null
    private var displayListenerRegistered = false
    private var screenThread: HandlerThread? = null
    private var screenHandler: Handler? = null
    @Volatile private var imageReader: ImageReader? = null
    @Volatile private var virtualDisplay: VirtualDisplay? = null
    @Volatile private var vdWidth = 0
    @Volatile private var vdHeight = 0

    // Accessed strictly on screenHandler thread.
    private var latestRgb: ByteArray? = null
    private var latestRgbDirty = false
    private var lastEmitMs = 0L
    private var earlyTriggerArmed = false

    private val displayListener = object : DisplayManager.DisplayListener {
        override fun onDisplayAdded(displayId: Int) = Unit
        override fun onDisplayRemoved(displayId: Int) = Unit
        override fun onDisplayChanged(displayId: Int) {
            if (displayId != Display.DEFAULT_DISPLAY || !running.get()) return
            val handler = screenHandler ?: return
            resizeVirtualDisplayIfNeeded(handler)
        }
    }

    private val imageAvailableListener = ImageReader.OnImageAvailableListener { reader ->
        val image = try {
            reader.acquireLatestImage()
        } catch (t: Throwable) {
            Log.w(TAG, "acquireLatestImage failed: ${t.message}")
            null
        } ?: return@OnImageAvailableListener

        try {
            val mode = screenMode.get()
            if (!running.get()) {
                return@OnImageAvailableListener
            }
            if (mode == ScreenMode.NONE) {
                if (latestRgb == null) {
                    extractRgb64x36(image)?.let { latestRgb = it }
                }
                return@OnImageAvailableListener
            }
            extractRgb64x36(image)?.let { rgb ->
                latestRgb = rgb
                latestRgbDirty = true
                val now = SystemClock.elapsedRealtime()
                val handler = screenHandler
                if (handler != null && !earlyTriggerArmed && (lastEmitMs == 0L || now - lastEmitMs >= SCREEN_INTERVAL_MS)) {
                    earlyTriggerArmed = true
                    sampleScheduled.set(true)
                    handler.removeCallbacks(sampleRunnable)
                    handler.postDelayed(sampleRunnable, SETTLE_DELAY_MS)
                }
            }
        } catch (t: Throwable) {
            Log.w(TAG, "Screen frame read failed", t)
        } finally {
            try { image.close() } catch (_: Throwable) {}
        }
    }

    private val projectionCallback = object : MediaProjection.Callback() {
        override fun onStop() {
            Log.i(TAG, "MediaProjection stopped by system/user")
            stop()
            onProjectionStopped()
        }
    }

    private val sampleRunnable = object : Runnable {
        override fun run() {
            if (!running.get()) {
                sampleScheduled.set(false)
                earlyTriggerArmed = false
                return
            }
            val mode = screenMode.get()
            if (mode == ScreenMode.SCREEN || mode == ScreenMode.FALLBACK) {
                earlyTriggerArmed = false
                emitLatestSample(fallback = mode == ScreenMode.FALLBACK)
                sampleScheduled.set(true)
                screenHandler?.postDelayed(this, SCREEN_INTERVAL_MS)
            } else {
                sampleScheduled.set(false)
                earlyTriggerArmed = false
            }
        }
    }

    val isActive: Boolean get() = running.get()
    val isScreenCaptureActive: Boolean
        get() = running.get() && virtualDisplay != null && screenMode.get() != ScreenMode.NONE

    fun setScreenSamplingMode(mode: ScreenMode) {
        val prev = screenMode.getAndSet(mode)
        if (!running.get()) {
            sampleScheduled.set(false)
            onStateChanged(false, false, "")
            return
        }
        // Do not cancel or reset an already-running periodic sampler when snapshots repeat.
        if (prev == mode && (mode == ScreenMode.NONE || (virtualDisplay != null && sampleScheduled.get()))) {
            return
        }
        val handler = screenHandler ?: return
        if (mode == ScreenMode.SCREEN || mode == ScreenMode.FALLBACK) {
            handler.post {
                val activeMode = screenMode.get()
                if (!running.get() || activeMode == ScreenMode.NONE) return@post
                val mp = projection
                val ok = if (mp != null) ensureVirtualDisplay(mp, handler) else false
                onStateChanged(audioActive.get(), ok, "")
                if (ok) {
                    if (prev == ScreenMode.NONE || !sampleScheduled.get()) {
                        latestRgbDirty = true
                        earlyTriggerArmed = false
                        sampleScheduled.set(true)
                        handler.removeCallbacks(sampleRunnable)
                        handler.postDelayed(sampleRunnable, 450L)
                    }
                }
            }
        } else {
            handler.post {
                handler.removeCallbacks(sampleRunnable)
                sampleScheduled.set(false)
                earlyTriggerArmed = false
                onStateChanged(audioActive.get(), false, "")
            }
        }
    }

    @SuppressLint("MissingPermission")
    fun start(mediaProjection: MediaProjection) {
        stop()
        if (!running.compareAndSet(false, true)) return

        projection = mediaProjection
        val handlerThread = HandlerThread("lumapod-screen-sampler").apply { start() }
        val handler = Handler(handlerThread.looper)
        screenThread = handlerThread
        screenHandler = handler

        try {
            mediaProjection.registerCallback(projectionCallback, handler)
        } catch (t: Throwable) {
            Log.w(TAG, "registerCallback failed", t)
        }

        val dm = context.getSystemService(DisplayManager::class.java)
        displayManager = dm
        if (dm != null) {
            try {
                dm.registerDisplayListener(displayListener, handler)
                displayListenerRegistered = true
            } catch (t: Throwable) {
                Log.w(TAG, "registerDisplayListener failed", t)
            }
        }

        // Create the aspect-ratio-matched VirtualDisplay immediately while the newly granted
        // MediaProjection token is active, so switching to Follow Screen never requires re-auth.
        handler.post {
            if (running.get()) {
                ensureVirtualDisplay(mediaProjection, handler)
            }
        }

        // Start 48 kHz stereo PCM16 AudioPlaybackCapture loop.
        val thread = Thread({ runAudioLoop(mediaProjection) }, "lumapod-audio-capture")
        thread.isDaemon = true
        audioThread = thread
        thread.start()
    }

    fun stop() {
        running.set(false)
        audioActive.set(false)
        screenMode.set(ScreenMode.NONE)
        sampleScheduled.set(false)

        if (displayListenerRegistered) {
            try { displayManager?.unregisterDisplayListener(displayListener) } catch (_: Throwable) {}
            displayListenerRegistered = false
        }
        displayManager = null

        screenHandler?.removeCallbacksAndMessages(null)
        releaseVirtualDisplay()
        latestRgb = null
        latestRgbDirty = false
        lastEmitMs = 0L
        earlyTriggerArmed = false

        try { audioRecord?.stop() } catch (_: Throwable) {}
        try { audioRecord?.release() } catch (_: Throwable) {}
        audioRecord = null

        try { pcmSocket?.close() } catch (_: Throwable) {}
        pcmSocket = null

        audioThread?.let { t ->
            if (t !== Thread.currentThread()) {
                try { t.join(500) } catch (_: Throwable) {}
            }
        }
        audioThread = null

        projection?.let { mp ->
            try { mp.unregisterCallback(projectionCallback) } catch (_: Throwable) {}
            try { mp.stop() } catch (_: Throwable) {}
        }
        projection = null

        screenThread?.quitSafely()
        screenThread = null
        screenHandler = null

        onStateChanged(false, false, "")
    }

    private fun computeCaptureSize(): Triple<Int, Int, Int> {
        val dm = context.resources.displayMetrics
        val wm = context.getSystemService(WindowManager::class.java)
        val realW: Int
        val realH: Int
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R && wm != null) {
            val bounds = wm.maximumWindowMetrics.bounds
            realW = bounds.width().coerceAtLeast(1)
            realH = bounds.height().coerceAtLeast(1)
        } else {
            realW = dm.widthPixels.coerceAtLeast(1)
            realH = dm.heightPixels.coerceAtLeast(1)
        }
        val density = dm.densityDpi.coerceAtLeast(160)
        val shortSide = minOf(realW, realH).toFloat()
        val scale = (TARGET_SHORT_SIDE / shortSide).coerceAtMost(1f)
        val capW = (((realW * scale).toInt() + 7) and 7.inv()).coerceAtLeast(64)
        val capH = (((realH * scale).toInt() + 7) and 7.inv()).coerceAtLeast(64)
        return Triple(capW, capH, density)
    }

    private fun ensureVirtualDisplay(mediaProjection: MediaProjection, handler: Handler): Boolean {
        synchronized(screenLock) {
            if (virtualDisplay != null && imageReader != null) return true
            return try {
                val (capW, capH, density) = computeCaptureSize()
                val reader = ImageReader.newInstance(capW, capH, PixelFormat.RGBA_8888, 3)
                reader.setOnImageAvailableListener(imageAvailableListener, handler)
                val vd = mediaProjection.createVirtualDisplay(
                    "LumaPodGlowSampler",
                    capW,
                    capH,
                    density,
                    DisplayManager.VIRTUAL_DISPLAY_FLAG_AUTO_MIRROR,
                    reader.surface,
                    null,
                    handler
                )
                if (vd == null) {
                    try { reader.close() } catch (_: Throwable) {}
                    false
                } else {
                    imageReader = reader
                    virtualDisplay = vd
                    vdWidth = capW
                    vdHeight = capH
                    Log.i(TAG, "Created VirtualDisplay ${capW}x${capH} (dpi=$density) for Follow Screen")
                    true
                }
            } catch (t: Throwable) {
                Log.w(TAG, "VirtualDisplay creation unavailable: ${t.message}")
                releaseVirtualDisplay()
                false
            }
        }
    }

    private fun resizeVirtualDisplayIfNeeded(handler: Handler) {
        synchronized(screenLock) {
            val vd = virtualDisplay ?: return
            val (capW, capH, density) = computeCaptureSize()
            if (capW == vdWidth && capH == vdHeight) return
            try {
                val newReader = ImageReader.newInstance(capW, capH, PixelFormat.RGBA_8888, 3)
                newReader.setOnImageAvailableListener(imageAvailableListener, handler)
                vd.resize(capW, capH, density)
                vd.surface = newReader.surface
                val oldReader = imageReader
                imageReader = newReader
                vdWidth = capW
                vdHeight = capH
                try { oldReader?.close() } catch (_: Throwable) {}
                Log.i(TAG, "Resized VirtualDisplay to ${capW}x${capH}")
            } catch (t: Throwable) {
                Log.w(TAG, "VirtualDisplay resize failed: ${t.message}")
            }
        }
    }

    private fun releaseVirtualDisplay() {
        synchronized(screenLock) {
            if (virtualDisplay != null) {
                Log.i(TAG, "Releasing VirtualDisplay")
            }
            try { virtualDisplay?.release() } catch (_: Throwable) {}
            virtualDisplay = null
            try { imageReader?.setOnImageAvailableListener(null, null) } catch (_: Throwable) {}
            try { imageReader?.close() } catch (_: Throwable) {}
            imageReader = null
            vdWidth = 0
            vdHeight = 0
        }
    }

    private fun extractRgb64x36(image: Image): ByteArray? {
        val imgW = image.width
        val imgH = image.height
        if (imgW <= 0 || imgH <= 0) return null
        val plane = image.planes[0]
        val buffer = plane.buffer
        val pixelStride = plane.pixelStride
        val rowStride = plane.rowStride
        val limit = buffer.limit()
        val rgb = ByteArray(SCREEN_W * SCREEN_H * 3)
        var dst = 0
        for (y in 0 until SCREEN_H) {
            val sy = (((2 * y + 1) * imgH) / (SCREEN_H * 2)).coerceIn(0, imgH - 1)
            val rowBase = sy * rowStride
            for (x in 0 until SCREEN_W) {
                val sx = (((2 * x + 1) * imgW) / (SCREEN_W * 2)).coerceIn(0, imgW - 1)
                val idx = rowBase + sx * pixelStride
                if (idx + 2 < limit) {
                    rgb[dst++] = buffer.get(idx)
                    rgb[dst++] = buffer.get(idx + 1)
                    rgb[dst++] = buffer.get(idx + 2)
                } else {
                    dst += 3
                }
            }
        }
        return rgb
    }

    private fun emitLatestSample(fallback: Boolean) {
        // Drain any unconsumed frame from ImageReader first so we always send the freshest screen.
        val reader = imageReader
        if (reader != null) {
            val fresh = try {
                reader.acquireLatestImage()
            } catch (_: Throwable) {
                null
            }
            if (fresh != null) {
                try {
                    extractRgb64x36(fresh)?.let {
                        latestRgb = it
                        latestRgbDirty = true
                    }
                } catch (t: Throwable) {
                    Log.w(TAG, "Screen frame read failed", t)
                } finally {
                    try { fresh.close() } catch (_: Throwable) {}
                }
            }
        }

        val rgb = latestRgb ?: return
        if (!latestRgbDirty && lastEmitMs != 0L) return
        latestRgbDirty = false
        lastEmitMs = SystemClock.elapsedRealtime()

        // Diagnostic average RGB summary for logcat verification (no pixel data persisted).
        var sumR = 0L
        var sumG = 0L
        var sumB = 0L
        var i = 0
        while (i < rgb.size) {
            sumR += rgb[i].toInt() and 0xFF
            sumG += rgb[i + 1].toInt() and 0xFF
            sumB += rgb[i + 2].toInt() and 0xFF
            i += 3
        }
        val count = SCREEN_W * SCREEN_H
        Log.i(
            TAG,
            "Sampled ${vdWidth}x${vdHeight} (fallback=$fallback) avgRGB=(${sumR / count},${sumG / count},${sumB / count})"
        )
        onScreenRgb(rgb, fallback)
    }

    private fun localizedString(resId: Int, vararg args: Any): String =
        LumaLocale.localizedContext(context).getString(resId, *args)

    @SuppressLint("MissingPermission")
    private fun runAudioLoop(mediaProjection: MediaProjection) {
        Process.setThreadPriority(Process.THREAD_PRIORITY_URGENT_AUDIO)
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.Q) {
            onStateChanged(false, false, localizedString(R.string.msg_capture_need_android10))
            return
        }
        try {
            val captureConfig = AudioPlaybackCaptureConfiguration.Builder(mediaProjection)
                .addMatchingUsage(AudioAttributes.USAGE_MEDIA)
                .addMatchingUsage(AudioAttributes.USAGE_GAME)
                .addMatchingUsage(AudioAttributes.USAGE_UNKNOWN)
                .build()

            val format = AudioFormat.Builder()
                .setEncoding(AudioFormat.ENCODING_PCM_16BIT)
                .setSampleRate(SAMPLE_RATE)
                .setChannelMask(AudioFormat.CHANNEL_IN_STEREO)
                .build()

            val minBuf = AudioRecord.getMinBufferSize(
                SAMPLE_RATE,
                AudioFormat.CHANNEL_IN_STEREO,
                AudioFormat.ENCODING_PCM_16BIT
            ).coerceAtLeast(FRAME_BYTES * 4)

            val record = AudioRecord.Builder()
                .setAudioFormat(format)
                .setBufferSizeInBytes(maxOf(minBuf, FRAME_BYTES * 8))
                .setAudioPlaybackCaptureConfig(captureConfig)
                .build()

            if (record.state != AudioRecord.STATE_INITIALIZED) {
                record.release()
                onStateChanged(false, false, localizedString(R.string.msg_capture_init_failed))
                return
            }

            audioRecord = record
            val sock = openPcmSocket()
            if (sock == null) {
                record.release()
                audioRecord = null
                onStateChanged(false, false, localizedString(R.string.msg_capture_pcm_socket_failed))
                return
            }
            pcmSocket = sock
            val out: OutputStream = sock.outputStream

            record.startRecording()
            audioActive.set(true)
            onStateChanged(true, isScreenCaptureActive, "")

            val chunk = ByteArray(FRAME_BYTES)
            while (running.get()) {
                val read = record.read(chunk, 0, chunk.size, AudioRecord.READ_BLOCKING)
                if (read > 0) {
                    val aligned = read and 3.inv()
                    if (aligned > 0) {
                        out.write(chunk, 0, aligned)
                    }
                } else if (read < 0) {
                    if (running.get()) {
                        audioActive.set(false)
                        onStateChanged(
                            false,
                            isScreenCaptureActive,
                            localizedString(R.string.msg_capture_read_interrupted, read)
                        )
                    }
                    break
                }
            }
        } catch (t: Throwable) {
            if (running.get()) {
                Log.e(TAG, "AudioPlaybackCapture failed", t)
                audioActive.set(false)
                onStateChanged(
                    false,
                    isScreenCaptureActive,
                    localizedString(R.string.msg_capture_failed, t.message ?: t.javaClass.simpleName)
                )
            }
        } finally {
            audioActive.set(false)
            try { audioRecord?.stop() } catch (_: Throwable) {}
            try { audioRecord?.release() } catch (_: Throwable) {}
            audioRecord = null
            try { pcmSocket?.close() } catch (_: Throwable) {}
            pcmSocket = null
        }
    }
}
