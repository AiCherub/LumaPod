// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.service

import android.app.KeyguardManager
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.content.IntentFilter
import android.os.PowerManager
import android.util.Log
import androidx.core.app.NotificationCompat
import androidx.core.content.ContextCompat
import com.lumapod.LumaApplication
import com.lumapod.R
import com.lumapod.i18n.LumaLocale
import com.lumapod.model.BackendMode
import com.lumapod.model.LumaUiState
import com.lumapod.ui.CaptureConsentActivity
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.withTimeoutOrNull

private const val TAG = "BootCapturePrompt"
private const val PROMPT_ID = 4103

internal fun capturePendingIntent(context: Context, id: String): PendingIntent =
    PendingIntent.getActivity(
        context, PROMPT_ID,
        CaptureConsentActivity.forSession(context, id).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK),
        PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
    )

internal fun LumaUiState.needsBootConsent() =
    backendMode == BackendMode.EMBEDDED && engineReady && snapshot.autoConnectLast &&
        snapshot.connected && !hasMediaProjection && !audioCaptureActive

// One child of the boot reconnect job. Opening the app, starting consent or
// stopping the service cancels the wait and removes any outstanding reminder.
internal suspend fun requestBootCapture(context: Context) {
    val states = LumaServiceHost.uiState
    val session = states.first { it.engineReady && it.snapshot.connected }
    if (!session.needsBootConsent()) return
    val id = session.snapshot.activeDeviceId
    fun stillPending(ui: LumaUiState) = ui.needsBootConsent() && ui.snapshot.activeDeviceId == id

    awaitUnlockedScreen(context)
    if (!stillPending(states.value)) return
    Log.i(TAG, "Boot reconnect ready, requesting capture consent")
    try {
        context.startActivity(
            CaptureConsentActivity.forSession(context, id).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
        )
    } catch (e: RuntimeException) {
        Log.w(TAG, "Cannot start capture consent from background", e)
    }

    // Background launch restrictions can silently discard startActivity().
    // A successful launch cancels this coroutine from CaptureConsentActivity.
    delay(2_000)
    if (!stillPending(states.value)) return
    val manager = context.getSystemService(NotificationManager::class.java) ?: return
    if (!manager.areNotificationsEnabled()) return
    Log.i(TAG, "Consent screen did not open, posting notification")
    val localized = LumaLocale.localizedContext(context)
    val notification = NotificationCompat.Builder(context, LumaApplication.CHANNEL_CAPTURE)
        .setSmallIcon(R.drawable.ic_stat_lumapod)
        .setContentTitle(localized.getString(R.string.notif_boot_capture_title))
        .setContentText(localized.getString(R.string.notif_boot_capture_text))
        .setContentIntent(capturePendingIntent(context, id))
        .setAutoCancel(true)
        .build()
    try {
        manager.notify(PROMPT_ID, notification)
        states.first { !stillPending(it) }
    } finally {
        manager.cancel(PROMPT_ID)
    }
}

private suspend fun awaitUnlockedScreen(context: Context) {
    val keyguard = context.getSystemService(KeyguardManager::class.java) ?: return
    val power = context.getSystemService(PowerManager::class.java) ?: return
    fun ready() = power.isInteractive && !keyguard.isKeyguardLocked
    if (ready()) return
    val changes = Channel<Unit>(Channel.CONFLATED)
    val receiver = object : BroadcastReceiver() {
        override fun onReceive(context: Context, intent: Intent) {
            changes.trySend(Unit)
        }
    }
    val filter = IntentFilter(Intent.ACTION_USER_PRESENT).apply { addAction(Intent.ACTION_SCREEN_ON) }
    ContextCompat.registerReceiver(context, receiver, filter, ContextCompat.RECEIVER_NOT_EXPORTED)
    try {
        // USER_PRESENT can arrive before the unlock animation has finished and
        // isKeyguardLocked() has caught up. Recheck briefly after each signal.
        while (!ready()) {
            val unlocked = withTimeoutOrNull(5_000) {
                while (!ready()) delay(200)
                true
            }
            if (unlocked == true) return
            changes.receive()
        }
    } finally {
        context.unregisterReceiver(receiver)
    }
}
