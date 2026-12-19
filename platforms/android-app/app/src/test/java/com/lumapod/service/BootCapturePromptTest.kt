// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.service

import com.lumapod.model.BackendMode
import com.lumapod.model.EngineSnapshot
import com.lumapod.model.LumaUiState
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class BootCapturePromptTest {
    private val speaker = EngineSnapshot(
        autoConnectLast = true, connected = true, activeDeviceId = "speaker"
    )
    private val session = LumaUiState(
        backendMode = BackendMode.EMBEDDED, engineReady = true, snapshot = speaker
    )

    @Test
    fun requiresAnEnabledConnectedEmbeddedSession() {
        assertTrue(session.needsBootConsent())
        assertFalse(session.copy(engineReady = false).needsBootConsent())
        assertFalse(session.copy(backendMode = BackendMode.DETECTING).needsBootConsent())
        assertFalse(session.copy(backendMode = BackendMode.MAGISK).needsBootConsent())
        assertFalse(session.copy(snapshot = speaker.copy(autoConnectLast = false)).needsBootConsent())
        assertFalse(session.copy(snapshot = speaker.copy(connected = false, busy = true)).needsBootConsent())
    }

    @Test
    fun neverReplacesAnExistingProjectionOrCapture() {
        assertFalse(session.copy(hasMediaProjection = true).needsBootConsent())
        assertFalse(session.copy(audioCaptureActive = true).needsBootConsent())
    }
}
