// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.ui

import androidx.annotation.StringRes
import com.lumapod.R
import com.lumapod.model.LumaUiState

/** Declaration order is the order shown on the first manual connection. */
internal enum class ConnectionPermission(
    val preference: String,
    @StringRes val titleRes: Int,
    @StringRes val messageRes: Int
) {
    ALBUM(
        "album_access_asked",
        R.string.perm_album_title,
        R.string.perm_album_message
    ),
    VOLUME(
        "volume_access_asked",
        R.string.perm_volume_title,
        R.string.perm_volume_message
    ),
    BOOT_POPUP(
        "boot_popup_asked",
        R.string.perm_boot_popup_title,
        R.string.perm_boot_popup_message
    );

    fun needsPrompt(ui: LumaUiState, canRequestBootPopup: () -> Boolean): Boolean = when (this) {
        ALBUM -> !ui.notificationAccessGranted
        VOLUME -> !ui.volumeKeyServiceEnabled
        BOOT_POPUP -> ui.snapshot.autoConnectLast && canRequestBootPopup()
    }
}
