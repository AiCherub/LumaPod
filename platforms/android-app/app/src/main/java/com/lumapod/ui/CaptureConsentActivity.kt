// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.ui

import android.Manifest
import android.app.Activity
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.media.projection.MediaProjectionConfig
import android.media.projection.MediaProjectionManager
import android.os.Build
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.result.contract.ActivityResultContracts
import androidx.core.content.ContextCompat
import com.lumapod.R
import com.lumapod.i18n.LumaLocale
import com.lumapod.model.BackendMode
import com.lumapod.service.LumaServiceHost

/** Shares the same system consent flow between manual connections and boot reconnects. */
class CaptureConsentActivity : ComponentActivity() {
    companion object {
        private const val EXTRA_CONNECT = "connectDevice"
        private const val EXTRA_SESSION = "connectedDevice"

        fun forConnection(context: Context, deviceId: String) =
            Intent(context, CaptureConsentActivity::class.java).putExtra(EXTRA_CONNECT, deviceId)

        fun forSession(context: Context, deviceId: String) =
            Intent(context, CaptureConsentActivity::class.java).putExtra(EXTRA_SESSION, deviceId)
    }

    override fun attachBaseContext(newBase: Context) {
        super.attachBaseContext(LumaLocale.wrap(newBase))
    }

    // Only a manual connect should issue a new connect command after the dialog.
    private val target get() = intent.getStringExtra(EXTRA_CONNECT)

    private val recordAudio = registerForActivityResult(ActivityResultContracts.RequestPermission()) { granted ->
        if (granted) requestProjection()
        else decline(getString(R.string.msg_need_record_audio))
    }

    private val projection = registerForActivityResult(ActivityResultContracts.StartActivityForResult()) { result ->
        val data = result.data
        if (result.resultCode == Activity.RESULT_OK && data != null) {
            if (isCurrentRequest()) {
                LumaServiceHost.startProjectionAndConnect(result.resultCode, data, target)
            }
            finish()
        } else {
            decline(getString(R.string.msg_capture_denied))
        }
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.Q || !isCurrentRequest()) {
            finish()
            return
        }
        LumaServiceHost.onCaptureConsentStarted()
        if (savedInstanceState != null) return // The result registry restores the in-flight request.
        if (ContextCompat.checkSelfPermission(this, Manifest.permission.RECORD_AUDIO) ==
            PackageManager.PERMISSION_GRANTED
        ) {
            requestProjection()
        } else {
            recordAudio.launch(Manifest.permission.RECORD_AUDIO)
        }
    }

    private fun isCurrentRequest(): Boolean {
        val ui = LumaServiceHost.uiState.value
        if (ui.backendMode != BackendMode.EMBEDDED || !ui.engineReady || ui.audioCaptureActive) return false
        return target != null || (ui.snapshot.connected &&
            ui.snapshot.activeDeviceId == intent.getStringExtra(EXTRA_SESSION))
    }

    private fun requestProjection() {
        if (!isCurrentRequest()) {
            finish()
            return
        }
        try {
            val manager = getSystemService(MediaProjectionManager::class.java)
                ?: return decline(getString(R.string.msg_capture_unsupported))
            val request = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE) {
                manager.createScreenCaptureIntent(MediaProjectionConfig.createConfigForDefaultDisplay())
            } else {
                manager.createScreenCaptureIntent()
            }
            projection.launch(request)
        } catch (e: RuntimeException) {
            decline(getString(R.string.msg_capture_launch_failed, e.message ?: e.javaClass.simpleName))
        }
    }

    private fun decline(message: String) {
        LumaServiceHost.emitMessage(message)
        if (isCurrentRequest()) target?.let(LumaServiceHost::connectDirect)
        finish()
    }
}
