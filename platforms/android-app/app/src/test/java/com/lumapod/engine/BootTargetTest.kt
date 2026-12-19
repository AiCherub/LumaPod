// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.engine

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import java.io.File

class BootTargetTest {
    @get:Rule val directory = TemporaryFolder()

    @Test
    fun usesExistingControllerSettingsAndFollowsSwitchChanges() {
        val file = File(directory.root, "luma_config.json")
        fun save(enabled: Boolean) {
            file.writeText("""{"lightMode":"album","autoConnectLast":$enabled,"lastConnectedId":"manual:192.168.1.7"}""")
        }
        save(true)
        assertTrue(GoEngineBridge.hasBootTarget(directory.root))
        save(false)
        assertFalse(GoEngineBridge.hasBootTarget(directory.root))
        save(true)
        assertTrue(GoEngineBridge.hasBootTarget(directory.root))
    }

    @Test
    fun skipsFirstRunMissingTargetsAndDamagedSettings() {
        val file = File(directory.root, "luma_config.json")
        assertFalse(GoEngineBridge.hasBootTarget(directory.root))
        for (text in listOf(
            "{",
            """{"autoConnectLast":true}""",
            """{"autoConnectLast":true,"lastConnectedId":"  "}""",
            """{"autoConnectLast":true,"lastConnectedId":null}""",
            """{"autoConnectLast":"true","lastConnectedId":"speaker"}""",
            """{"lastConnectedId":"speaker"}"""
        )) {
            file.writeText(text)
            assertFalse(text, GoEngineBridge.hasBootTarget(directory.root))
        }
    }
}
