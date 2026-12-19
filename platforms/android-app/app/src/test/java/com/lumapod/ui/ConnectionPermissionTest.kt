// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.ui

import com.lumapod.model.EngineSnapshot
import com.lumapod.model.LumaUiState
import com.lumapod.ui.ConnectionPermission.ALBUM
import com.lumapod.ui.ConnectionPermission.BOOT_POPUP
import com.lumapod.ui.ConnectionPermission.VOLUME
import org.junit.Assert.assertEquals
import org.junit.Test

class ConnectionPermissionTest {
    private fun prompts(ui: LumaUiState) =
        ConnectionPermission.entries.filter { it.needsPrompt(ui) { true } }

    @Test
    fun albumAndVolumeAreIndependentAndPrecedeBootSetup() {
        val ui = LumaUiState()
        assertEquals(listOf(ALBUM, VOLUME, BOOT_POPUP), prompts(ui))
        assertEquals(listOf(VOLUME, BOOT_POPUP), prompts(ui.copy(notificationAccessGranted = true)))
        assertEquals(listOf(ALBUM, BOOT_POPUP), prompts(ui.copy(volumeKeyServiceEnabled = true)))
    }

    @Test
    fun disablingAutoConnectOnlyHidesBootSetup() {
        val ui = LumaUiState(snapshot = EngineSnapshot(autoConnectLast = false))
        assertEquals(listOf(ALBUM, VOLUME), prompts(ui))
        assertEquals(emptyList<ConnectionPermission>(), prompts(ui.copy(
            notificationAccessGranted = true, volumeKeyServiceEnabled = true
        )))
    }
}
