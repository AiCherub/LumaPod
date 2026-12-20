// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.service

import android.app.NotificationManager
import android.app.PendingIntent
import android.app.UiModeManager
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.content.res.Configuration
import android.os.Handler
import android.os.Looper
import android.util.Log
import android.widget.Toast
import androidx.core.app.NotificationCompat
import com.lumapod.LumaApplication
import com.lumapod.R
import com.lumapod.i18n.LumaLocale
import com.lumapod.model.LatencyPreset
import com.lumapod.ui.MainActivity

/**
 * Delivers localized stutter alerts appropriately per device form factor:
 *  - Android TV: shows a system Toast prompting the user to pick a higher latency.
 *  - Other Android devices: posts a notification that opens the Audio Settings tab.
 */
object StutterNotifier {
    private const val TAG = "StutterNotifier"
    private const val NOTIF_ID_STUTTER = 4105

    fun isTvDevice(context: Context): Boolean {
        val uiModeManager = context.getSystemService(Context.UI_MODE_SERVICE) as? UiModeManager
        val isTelevision = uiModeManager?.currentModeType == Configuration.UI_MODE_TYPE_TELEVISION
        val hasLeanback = context.packageManager.hasSystemFeature(PackageManager.FEATURE_LEANBACK)
        val noTouch = !context.packageManager.hasSystemFeature(PackageManager.FEATURE_TOUCHSCREEN)
        return isTelevision || hasLeanback || noTouch
    }

    fun notify(context: Context, latencyMs: Int) {
        val appCtx = context.applicationContext
        val localized = LumaLocale.localizedContext(appCtx)
        val latencyLabel = LatencyPreset.formatMs(latencyMs)

        if (isTvDevice(appCtx)) {
            val text = localized.getString(R.string.stutter_alert_toast, latencyLabel)
            Handler(Looper.getMainLooper()).post {
                try {
                    Toast.makeText(localized, text, Toast.LENGTH_LONG).show()
                } catch (t: Throwable) {
                    Log.w(TAG, "Failed to show stutter toast on TV", t)
                }
            }
            return
        }

        (appCtx as? LumaApplication)?.createNotificationChannels(appCtx)
        val openAudioIntent = Intent(appCtx, MainActivity::class.java).apply {
            addFlags(Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_SINGLE_TOP or Intent.FLAG_ACTIVITY_CLEAR_TOP)
            putExtra(MainActivity.EXTRA_INITIAL_TAB, MainActivity.TAB_AUDIO)
        }
        val pendingIntent = PendingIntent.getActivity(
            appCtx,
            NOTIF_ID_STUTTER,
            openAudioIntent,
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
        )
        val title = localized.getString(R.string.stutter_alert_title)
        val body = localized.getString(R.string.stutter_alert_body, latencyLabel)
        val notif = NotificationCompat.Builder(appCtx, LumaApplication.CHANNEL_STUTTER)
            .setSmallIcon(R.drawable.ic_stat_lumapod)
            .setContentTitle(title)
            .setContentText(body)
            .setStyle(NotificationCompat.BigTextStyle().bigText(body))
            .setContentIntent(pendingIntent)
            .setAutoCancel(true)
            .setPriority(NotificationCompat.PRIORITY_HIGH)
            .setCategory(NotificationCompat.CATEGORY_RECOMMENDATION)
            .setVisibility(NotificationCompat.VISIBILITY_PUBLIC)
            .build()
        try {
            val mgr = appCtx.getSystemService(NotificationManager::class.java) ?: return
            mgr.notify(NOTIF_ID_STUTTER, notif)
        } catch (t: Throwable) {
            Log.w(TAG, "Failed to post stutter notification", t)
        }
    }
}

/**
 * Receives stutter alerts dispatched by the root Magisk daemon (`lumapodd`) when running on
 * non-TV Android devices so a native notification can be posted even if the app UI is closed.
 */
class StutterNoticeReceiver : BroadcastReceiver() {
    companion object {
        const val ACTION_STUTTER_NOTICE = "com.lumapod.action.STUTTER_NOTICE"
        const val EXTRA_LATENCY_MS = "latencyMs"
    }

    override fun onReceive(context: Context, intent: Intent?) {
        if (intent?.action != ACTION_STUTTER_NOTICE) return
        val latencyMs = intent.getIntExtra(EXTRA_LATENCY_MS, LatencyPreset.LOW.defaultMs)
        StutterNotifier.notify(context, latencyMs)
    }
}
