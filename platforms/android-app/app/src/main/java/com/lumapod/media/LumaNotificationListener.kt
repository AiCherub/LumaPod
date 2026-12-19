// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.media

import android.content.ComponentName
import android.content.Context
import android.graphics.Bitmap
import android.media.MediaMetadata
import android.media.session.MediaController
import android.media.session.MediaSessionManager
import android.media.session.PlaybackState
import android.provider.Settings
import android.service.notification.NotificationListenerService
import android.util.Log
import com.lumapod.service.LumaServiceHost
import java.io.ByteArrayOutputStream
import java.util.concurrent.Executors

/**
 * Standard non-root NotificationListenerService used solely to read active
 * OS MediaSession metadata & album artwork for HomePod Sound Glow.
 */
class LumaNotificationListener : NotificationListenerService() {

    companion object {
        private const val TAG = "LumaMediaListener"

        fun isPermissionGranted(context: Context): Boolean {
            val enabled = Settings.Secure.getString(
                context.contentResolver,
                "enabled_notification_listeners"
            ) ?: return false
            val flat = ComponentName(context, LumaNotificationListener::class.java).flattenToString()
            val shortFlat = ComponentName(context, LumaNotificationListener::class.java).flattenToShortString()
            return enabled.split(':').any { it == flat || it == shortFlat }
        }
    }

    private var sessionManager: MediaSessionManager? = null
    private var trackedController: MediaController? = null
    private val worker = Executors.newSingleThreadExecutor { r ->
        Thread(r, "lumapod-media-meta").apply { isDaemon = true }
    }

    private val sessionsListener = MediaSessionManager.OnActiveSessionsChangedListener { controllers ->
        bindBestController(controllers.orEmpty())
    }

    private val controllerCallback = object : MediaController.Callback() {
        override fun onMetadataChanged(metadata: MediaMetadata?) {
            pushMetadata(trackedController, metadata)
        }

        override fun onPlaybackStateChanged(state: PlaybackState?) {
            refreshActiveSessions()
        }

        override fun onSessionDestroyed() {
            refreshActiveSessions()
        }
    }

    override fun onListenerConnected() {
        super.onListenerConnected()
        LumaServiceHost.onNotificationListenerStateChanged(true)
        LumaServiceHost.probeMagiskSilently(this)
        sessionManager = getSystemService(Context.MEDIA_SESSION_SERVICE) as? MediaSessionManager
        val component = ComponentName(this, LumaNotificationListener::class.java)
        try {
            sessionManager?.addOnActiveSessionsChangedListener(sessionsListener, component)
            refreshActiveSessions()
        } catch (t: Throwable) {
            Log.w(TAG, "Failed to register MediaSession listener", t)
        }
    }

    override fun onListenerDisconnected() {
        unregisterCurrentController()
        try {
            sessionManager?.removeOnActiveSessionsChangedListener(sessionsListener)
        } catch (_: Throwable) {
        }
        LumaServiceHost.onNotificationListenerStateChanged(false)
        super.onListenerDisconnected()
    }

    override fun onDestroy() {
        unregisterCurrentController()
        try {
            sessionManager?.removeOnActiveSessionsChangedListener(sessionsListener)
        } catch (_: Throwable) {
        }
        worker.shutdownNow()
        super.onDestroy()
    }

    private fun refreshActiveSessions() {
        val mgr = sessionManager ?: return
        val component = ComponentName(this, LumaNotificationListener::class.java)
        try {
            val list = mgr.getActiveSessions(component)
            bindBestController(list)
        } catch (t: Throwable) {
            Log.w(TAG, "getActiveSessions failed", t)
        }
    }

    private fun bindBestController(controllers: List<MediaController>) {
        val candidates = controllers.filter { it.packageName != packageName }
        val chosen = candidates.firstOrNull { it.playbackState?.state == PlaybackState.STATE_PLAYING }
            ?: candidates.firstOrNull {
                val st = it.playbackState?.state
                st == PlaybackState.STATE_BUFFERING || st == PlaybackState.STATE_PAUSED
            }
            ?: candidates.firstOrNull()

        if (chosen?.sessionToken != trackedController?.sessionToken) {
            unregisterCurrentController()
            trackedController = chosen
            chosen?.registerCallback(controllerCallback)
        }

        if (chosen == null) {
            LumaServiceHost.clearMediaTrack()
        } else {
            pushMetadata(chosen, chosen.metadata)
        }
    }

    private fun unregisterCurrentController() {
        try {
            trackedController?.unregisterCallback(controllerCallback)
        } catch (_: Throwable) {
        }
        trackedController = null
    }

    private fun pushMetadata(controller: MediaController?, metadata: MediaMetadata?) {
        if (controller == null || metadata == null) {
            LumaServiceHost.clearMediaTrack()
            return
        }
        val title = metadata.getString(MediaMetadata.METADATA_KEY_TITLE).orEmpty()
        val artist = metadata.getString(MediaMetadata.METADATA_KEY_ARTIST)
            ?: metadata.getString(MediaMetadata.METADATA_KEY_ALBUM_ARTIST)
            ?: ""
        val album = metadata.getString(MediaMetadata.METADATA_KEY_ALBUM).orEmpty()
        val source = controller.packageName.orEmpty()
        val bitmap = metadata.getBitmap(MediaMetadata.METADATA_KEY_ALBUM_ART)
            ?: metadata.getBitmap(MediaMetadata.METADATA_KEY_ART)

        if (title.isBlank() && artist.isBlank() && bitmap == null) {
            LumaServiceHost.clearMediaTrack()
            return
        }

        worker.execute {
            val jpegBytes = bitmap?.let(::encodeThumbnailJpeg)
            LumaServiceHost.updateMediaTrack(
                title = title,
                artist = artist,
                album = album,
                source = source,
                artworkBytes = jpegBytes
            )
        }
    }

    private fun encodeThumbnailJpeg(bitmap: Bitmap): ByteArray? {
        return try {
            val maxDim = 256
            val scaled = if (bitmap.width > maxDim || bitmap.height > maxDim) {
                val ratio = minOf(maxDim.toFloat() / bitmap.width, maxDim.toFloat() / bitmap.height)
                Bitmap.createScaledBitmap(
                    bitmap,
                    (bitmap.width * ratio).toInt().coerceAtLeast(1),
                    (bitmap.height * ratio).toInt().coerceAtLeast(1),
                    true
                )
            } else {
                bitmap
            }
            val out = ByteArrayOutputStream()
            scaled.compress(Bitmap.CompressFormat.JPEG, 85, out)
            if (scaled !== bitmap) scaled.recycle()
            out.toByteArray()
        } catch (_: Throwable) {
            null
        }
    }
}
