// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.service

import android.content.BroadcastReceiver
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.util.Log
import com.lumapod.engine.GoEngineBridge
import kotlin.concurrent.thread

class BootCompletedReceiver : BroadcastReceiver() {
    companion object {
        private const val TAG = "BootCompletedReceiver"

        // Leave the manifest enabled for upgrades. Once the engine has reported
        // its settings, avoid even waking the app for an unwanted boot broadcast.
        internal fun setEnabled(context: Context, enabled: Boolean) {
            val component = ComponentName(context, BootCompletedReceiver::class.java)
            val manager = context.packageManager
            val state = if (enabled) {
                PackageManager.COMPONENT_ENABLED_STATE_DEFAULT
            } else {
                PackageManager.COMPONENT_ENABLED_STATE_DISABLED
            }
            try {
                if (manager.getComponentEnabledSetting(component) != state) {
                    manager.setComponentEnabledSetting(component, state, PackageManager.DONT_KILL_APP)
                }
            } catch (e: RuntimeException) {
                Log.w(TAG, "Cannot change boot receiver state", e)
            }
        }
    }

    override fun onReceive(context: Context, intent: Intent) {
        if (intent.action != Intent.ACTION_BOOT_COMPLETED) return
        val app = context.applicationContext
        // The module's service.sh waits for sys.boot_completed and DHCP before
        // starting lumapodd. A failed socket probe alone cannot rule it out yet.
        if (app.applicationInfo.sourceDir == "/system/app/LumaPod/LumaPod.apk") return

        val pending = goAsync()
        thread(name = "lumapod-boot") {
            try {
                if (GoEngineBridge.hasBootTarget(GoEngineBridge.dataDir(app))) {
                    LumaServiceHost.startAfterBoot(app)
                }
            } catch (e: Exception) {
                Log.w(TAG, "Cannot start boot reconnect", e)
            } finally {
                pending.finish()
            }
        }
    }
}
