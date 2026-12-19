// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.ui.components

import android.graphics.Color as AndroidColor
import android.view.WindowManager
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Button
import androidx.compose.material3.FilledTonalButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.RadioButton
import androidx.compose.material3.Slider
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateListOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.input.key.Key
import androidx.compose.ui.input.key.KeyEventType
import androidx.compose.ui.input.key.key
import androidx.compose.ui.input.key.onPreviewKeyEvent
import androidx.compose.ui.input.key.type
import androidx.compose.ui.platform.LocalClipboardManager
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalView
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.unit.dp
import androidx.compose.ui.window.DialogWindowProvider
import com.lumapod.R
import com.lumapod.i18n.AppLanguage
import com.lumapod.model.CURATED_SWATCHES
import com.lumapod.model.DeviceView
import com.lumapod.model.PairingPrompt
import com.lumapod.model.formatHexColor
import com.lumapod.model.parseHexColorInt
import com.lumapod.ui.theme.tvFocusRing

@Composable
fun AddManualDeviceDialog(
    onDismiss: () -> Unit,
    onAdd: (host: String, port: Int, name: String, password: String) -> Unit
) {
    val context = LocalContext.current
    var host by remember { mutableStateOf("") }
    var portText by remember { mutableStateOf("7000") }
    var name by remember { mutableStateOf("") }
    var password by remember { mutableStateOf("") }
    var errorText by remember { mutableStateOf("") }

    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text(stringResource(R.string.dialog_add_manual_title)) },
        text = {
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .verticalScroll(rememberScrollState()),
                verticalArrangement = Arrangement.spacedBy(10.dp)
            ) {
                OutlinedTextField(
                    value = host,
                    onValueChange = { host = it; errorText = "" },
                    label = { Text(stringResource(R.string.dialog_add_manual_host_label)) },
                    placeholder = { Text(stringResource(R.string.dialog_add_manual_host_hint)) },
                    singleLine = true,
                    modifier = Modifier.fillMaxWidth()
                )
                OutlinedTextField(
                    value = portText,
                    onValueChange = { portText = it.filter { ch -> ch.isDigit() }; errorText = "" },
                    label = { Text(stringResource(R.string.dialog_add_manual_port_label)) },
                    singleLine = true,
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Number),
                    modifier = Modifier.fillMaxWidth()
                )
                OutlinedTextField(
                    value = name,
                    onValueChange = { name = it },
                    label = { Text(stringResource(R.string.dialog_add_manual_name_label)) },
                    placeholder = { Text(stringResource(R.string.dialog_add_manual_name_hint)) },
                    singleLine = true,
                    modifier = Modifier.fillMaxWidth()
                )
                OutlinedTextField(
                    value = password,
                    onValueChange = { password = it },
                    label = { Text(stringResource(R.string.dialog_add_manual_pwd_label)) },
                    singleLine = true,
                    visualTransformation = PasswordVisualTransformation(),
                    modifier = Modifier.fillMaxWidth()
                )
                if (errorText.isNotBlank()) {
                    Text(
                        text = errorText,
                        color = MaterialTheme.colorScheme.error,
                        style = MaterialTheme.typography.bodySmall
                    )
                }
            }
        },
        confirmButton = {
            Button(
                onClick = {
                    val trimmedHost = host.trim()
                    if (trimmedHost.isEmpty() || trimmedHost.contains("://") || trimmedHost.contains('/')) {
                        errorText = context.getString(R.string.dialog_add_manual_err_host)
                        return@Button
                    }
                    val port = if (portText.isBlank()) 7000 else portText.toIntOrNull() ?: -1
                    if (port !in 1..65535) {
                        errorText = context.getString(R.string.dialog_add_manual_err_port)
                        return@Button
                    }
                    onAdd(trimmedHost, port, name.trim(), password)
                },
                modifier = Modifier.tvFocusRing(CircleShape)
            ) {
                Text(stringResource(R.string.dialog_add_manual_save))
            }
        },
        dismissButton = {
            TextButton(
                onClick = onDismiss,
                modifier = Modifier.tvFocusRing(CircleShape)
            ) {
                Text(stringResource(R.string.action_cancel))
            }
        }
    )
}

@Composable
fun PairingDialog(
    prompt: PairingPrompt,
    onSubmitPin: (String) -> Unit,
    onSubmitPassword: (deviceId: String, targetId: String, password: String) -> Unit,
    onCancel: () -> Unit
) {
    val context = LocalContext.current
    val isPin = prompt.kind == "pin"
    var code by remember(prompt) { mutableStateOf("") }
    var error by remember(prompt) { mutableStateOf("") }

    val deviceDisplay = prompt.deviceName.ifBlank { stringResource(R.string.device_default_name) }
    AlertDialog(
        onDismissRequest = onCancel,
        title = {
            Text(
                text = stringResource(
                    if (isPin) R.string.dialog_pairing_title_pin else R.string.dialog_pairing_title_pwd,
                    deviceDisplay
                )
            )
        },
        text = {
            val view = LocalView.current
            DisposableEffect(view) {
                val window = (view.parent as? DialogWindowProvider)?.window
                window?.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
                onDispose {}
            }
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Text(
                    text = stringResource(
                        if (isPin) R.string.dialog_pairing_desc_pin else R.string.dialog_pairing_desc_pwd
                    ),
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
                OutlinedTextField(
                    value = code,
                    onValueChange = { code = it; error = "" },
                    label = {
                        Text(
                            stringResource(
                                if (isPin) R.string.dialog_pairing_label_pin else R.string.dialog_pairing_label_pwd
                            )
                        )
                    },
                    singleLine = true,
                    visualTransformation = PasswordVisualTransformation(),
                    keyboardOptions = KeyboardOptions(
                        keyboardType = if (isPin) KeyboardType.NumberPassword else KeyboardType.Password
                    ),
                    modifier = Modifier.fillMaxWidth()
                )
                if (error.isNotBlank()) {
                    Text(error, color = MaterialTheme.colorScheme.error, style = MaterialTheme.typography.bodySmall)
                }
            }
        },
        confirmButton = {
            Button(
                onClick = {
                    if (code.isBlank()) {
                        error = context.getString(
                            if (isPin) R.string.dialog_pairing_err_pin else R.string.dialog_pairing_err_pwd
                        )
                        return@Button
                    }
                    if (isPin) {
                        onSubmitPin(code.trim())
                    } else {
                        onSubmitPassword(prompt.deviceId, prompt.targetId, code)
                    }
                },
                modifier = Modifier.tvFocusRing(CircleShape)
            ) {
                Text(stringResource(R.string.action_connect))
            }
        },
        dismissButton = {
            TextButton(
                onClick = onCancel,
                modifier = Modifier.tvFocusRing(CircleShape)
            ) {
                Text(stringResource(R.string.action_cancel))
            }
        }
    )
}

@Composable
fun RemoveDeviceDialog(
    device: DeviceView,
    onDismiss: () -> Unit,
    onConfirm: () -> Unit
) {
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text(stringResource(R.string.dialog_remove_title, device.displayName)) },
        text = { Text(stringResource(R.string.dialog_remove_desc)) },
        confirmButton = {
            Button(
                onClick = onConfirm,
                modifier = Modifier.tvFocusRing(CircleShape)
            ) {
                Text(stringResource(R.string.action_remove))
            }
        },
        dismissButton = {
            TextButton(
                onClick = onDismiss,
                modifier = Modifier.tvFocusRing(CircleShape)
            ) {
                Text(stringResource(R.string.action_cancel))
            }
        }
    )
}

@Composable
fun CustomColorsDialog(
    initialColors: List<String>,
    onDismiss: () -> Unit,
    onApply: (List<String>) -> Unit
) {
    val draft = remember {
        mutableStateListOf(
            parseHexColorInt(initialColors.getOrElse(0) { "#9A75FF" }),
            parseHexColorInt(initialColors.getOrElse(1) { "#E98BDD" }),
            parseHexColorInt(initialColors.getOrElse(2) { "#6FBBFF" })
        )
    }
    var selectedSlot by remember { mutableIntStateOf(0) }

    val hsv = FloatArray(3)
    AndroidColor.colorToHSV(draft[selectedSlot], hsv)
    var hue by remember(selectedSlot, draft[selectedSlot]) { mutableFloatStateOf(hsv[0]) }
    var sat by remember(selectedSlot, draft[selectedSlot]) { mutableFloatStateOf(hsv[1]) }
    var value by remember(selectedSlot, draft[selectedSlot]) { mutableFloatStateOf(hsv[2]) }

    fun updateSlotFromHsv(h: Float, s: Float, v: Float) {
        hue = h.coerceIn(0f, 360f)
        sat = s.coerceIn(0f, 1f)
        value = v.coerceIn(0.15f, 1f)
        draft[selectedSlot] = AndroidColor.HSVToColor(floatArrayOf(hue, sat, value))
    }

    fun stepSwatch(slot: Int, delta: Int) {
        val curHex = formatHexColor(draft[slot])
        val idx = CURATED_SWATCHES.indexOfFirst { it.equals(curHex, ignoreCase = true) }.let {
            if (it < 0) 0 else it
        }
        val next = Math.floorMod(idx + delta, CURATED_SWATCHES.size)
        draft[slot] = parseHexColorInt(CURATED_SWATCHES[next])
    }

    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text(stringResource(R.string.dialog_colors_title)) },
        text = {
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .verticalScroll(rememberScrollState()),
                verticalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                // Live gradient preview bar
                Box(
                    modifier = Modifier
                        .fillMaxWidth()
                        .height(36.dp)
                        .clip(RoundedCornerShape(18.dp))
                        .background(
                            Brush.horizontalGradient(
                                listOf(Color(draft[0]), Color(draft[1]), Color(draft[2]))
                            )
                        )
                )

                // 3 selectable color slots (also supports D-pad Left/Right cycling!)
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.spacedBy(8.dp)
                ) {
                    for (i in 0..2) {
                        val active = selectedSlot == i
                        Surface(
                            modifier = Modifier
                                .weight(1f)
                                .tvFocusRing(RoundedCornerShape(14.dp))
                                .onPreviewKeyEvent { event ->
                                    if (event.type == KeyEventType.KeyDown && active) {
                                        when (event.key) {
                                            Key.DirectionLeft -> { stepSwatch(i, -1); true }
                                            Key.DirectionRight -> { stepSwatch(i, 1); true }
                                            else -> false
                                        }
                                    } else false
                                }
                                .clip(RoundedCornerShape(14.dp))
                                .clickable { selectedSlot = i },
                            shape = RoundedCornerShape(14.dp),
                            color = if (active) MaterialTheme.colorScheme.primaryContainer
                            else MaterialTheme.colorScheme.surfaceContainerHigh
                        ) {
                            Column(
                                modifier = Modifier.padding(vertical = 8.dp, horizontal = 6.dp),
                                horizontalAlignment = Alignment.CenterHorizontally,
                                verticalArrangement = Arrangement.spacedBy(4.dp)
                            ) {
                                Box(
                                    modifier = Modifier
                                        .size(22.dp)
                                        .clip(CircleShape)
                                        .background(Color(draft[i]))
                                        .border(1.5.dp, Color.White.copy(alpha = 0.7f), CircleShape)
                                )
                                Text(
                                    text = stringResource(R.string.dialog_colors_slot, i + 1),
                                    style = MaterialTheme.typography.labelMedium,
                                    fontWeight = if (active) FontWeight.Bold else FontWeight.Medium
                                )
                                Text(
                                    text = formatHexColor(draft[i]),
                                    style = MaterialTheme.typography.labelSmall,
                                    fontFamily = FontFamily.Monospace
                                )
                            }
                        }
                    }
                }

                // Curated 16 Swatches Grid (4x4, D-pad friendly)
                Text(
                    text = stringResource(R.string.dialog_colors_swatches_hint),
                    style = MaterialTheme.typography.labelMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
                Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    for (rowIdx in 0 until 4) {
                        Row(
                            modifier = Modifier.fillMaxWidth(),
                            horizontalArrangement = Arrangement.spacedBy(8.dp)
                        ) {
                            for (colIdx in 0 until 4) {
                                val hex = CURATED_SWATCHES[rowIdx * 4 + colIdx]
                                val swatchInt = parseHexColorInt(hex)
                                val chosen = (draft[selectedSlot] and 0xFFFFFF) == (swatchInt and 0xFFFFFF)
                                Box(
                                    modifier = Modifier
                                        .weight(1f)
                                        .height(34.dp)
                                        .tvFocusRing(RoundedCornerShape(10.dp), scaleOnFocus = 1.08f)
                                        .clip(RoundedCornerShape(10.dp))
                                        .background(Color(swatchInt))
                                        .then(
                                            if (chosen) Modifier.border(2.5.dp, Color.White, RoundedCornerShape(10.dp))
                                            else Modifier
                                        )
                                        .clickable { draft[selectedSlot] = swatchInt }
                                )
                            }
                        }
                    }
                }

                // Fine HSV Sliders
                Column(verticalArrangement = Arrangement.spacedBy(2.dp)) {
                    Text(stringResource(R.string.dialog_colors_hue, hue.toInt()), style = MaterialTheme.typography.labelSmall)
                    Slider(
                        value = hue,
                        onValueChange = { updateSlotFromHsv(it, sat, value) },
                        valueRange = 0f..360f
                    )
                    Text(stringResource(R.string.dialog_colors_sat, (sat * 100).toInt()), style = MaterialTheme.typography.labelSmall)
                    Slider(
                        value = sat,
                        onValueChange = { updateSlotFromHsv(hue, it, value) },
                        valueRange = 0f..1f
                    )
                    Text(stringResource(R.string.dialog_colors_val, (value * 100).toInt()), style = MaterialTheme.typography.labelSmall)
                    Slider(
                        value = value,
                        onValueChange = { updateSlotFromHsv(hue, sat, it) },
                        valueRange = 0.15f..1f
                    )
                }
            }
        },
        confirmButton = {
            Button(
                onClick = { onApply(draft.map { formatHexColor(it) }) },
                modifier = Modifier.tvFocusRing(CircleShape)
            ) {
                Text(stringResource(R.string.dialog_colors_apply))
            }
        },
        dismissButton = {
            TextButton(
                onClick = onDismiss,
                modifier = Modifier.tvFocusRing(CircleShape)
            ) {
                Text(stringResource(R.string.action_cancel))
            }
        }
    )
}

@Composable
fun RunModeGuideDialog(onDismiss: () -> Unit) {
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text(stringResource(R.string.dialog_runmode_title)) },
        text = {
            Column(
                modifier = Modifier.verticalScroll(rememberScrollState()),
                verticalArrangement = Arrangement.spacedBy(10.dp)
            ) {
                Text(
                    text = stringResource(R.string.dialog_runmode_magisk_heading),
                    style = MaterialTheme.typography.titleSmall
                )
                Text(
                    text = stringResource(R.string.dialog_runmode_magisk_body),
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
                Text(
                    text = stringResource(R.string.dialog_runmode_embedded_heading),
                    style = MaterialTheme.typography.titleSmall
                )
                Text(
                    text = stringResource(R.string.dialog_runmode_embedded_body),
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
        },
        confirmButton = {
            Button(
                onClick = onDismiss,
                modifier = Modifier.tvFocusRing(CircleShape)
            ) {
                Text(stringResource(R.string.action_got_it))
            }
        }
    )
}

@Composable
fun SoundGlowGuideDialog(onDismiss: () -> Unit) {
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text(stringResource(R.string.dialog_guide_title)) },
        text = {
            Column(
                modifier = Modifier.verticalScroll(rememberScrollState()),
                verticalArrangement = Arrangement.spacedBy(10.dp)
            ) {
                Text(
                    text = stringResource(R.string.dialog_guide_h1),
                    style = MaterialTheme.typography.titleSmall
                )
                Text(
                    text = stringResource(R.string.dialog_guide_b1),
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
                Text(
                    text = stringResource(R.string.dialog_guide_h2),
                    style = MaterialTheme.typography.titleSmall
                )
                Text(
                    text = stringResource(R.string.dialog_guide_b2),
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
                Text(
                    text = stringResource(R.string.dialog_guide_h3),
                    style = MaterialTheme.typography.titleSmall
                )
                Text(
                    text = stringResource(R.string.dialog_guide_b3),
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
                Text(
                    text = stringResource(R.string.dialog_guide_h4),
                    style = MaterialTheme.typography.titleSmall
                )
                Text(
                    text = stringResource(R.string.dialog_guide_b4),
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
                Text(
                    text = stringResource(R.string.dialog_guide_h5),
                    style = MaterialTheme.typography.titleSmall
                )
                Text(
                    text = stringResource(R.string.dialog_guide_b5),
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
        },
        confirmButton = {
            Button(
                onClick = onDismiss,
                modifier = Modifier.tvFocusRing(CircleShape)
            ) {
                Text(stringResource(R.string.action_got_it))
            }
        }
    )
}

@Composable
fun ConnectionPermissionDialog(title: String, message: String, onChoice: (Boolean) -> Unit) {
    AlertDialog(
        onDismissRequest = { onChoice(false) },
        title = { Text(title) },
        text = { Text(message) },
        confirmButton = {
            Button(onClick = { onChoice(true) }, modifier = Modifier.tvFocusRing(CircleShape)) {
                Text(stringResource(R.string.action_confirm))
            }
        },
        dismissButton = {
            TextButton(onClick = { onChoice(false) }, modifier = Modifier.tvFocusRing(CircleShape)) {
                Text(stringResource(R.string.action_skip))
            }
        }
    )
}

@Composable
fun VolumeKeyPermissionDialog(
    onOpenAppDetails: () -> Unit,
    onOpenAccessibility: () -> Unit,
    onDismiss: () -> Unit
) {
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text(stringResource(R.string.dialog_volkey_title)) },
        text = {
            Column(
                modifier = Modifier.verticalScroll(rememberScrollState()),
                verticalArrangement = Arrangement.spacedBy(10.dp)
            ) {
                Text(
                    text = stringResource(R.string.dialog_volkey_body1),
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
                Text(
                    text = stringResource(R.string.dialog_volkey_body2),
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
        },
        confirmButton = {
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                FilledTonalButton(
                    onClick = onOpenAppDetails,
                    modifier = Modifier.tvFocusRing(CircleShape)
                ) {
                    Text(stringResource(R.string.dialog_volkey_btn_app_info))
                }
                Button(
                    onClick = onOpenAccessibility,
                    modifier = Modifier.tvFocusRing(CircleShape)
                ) {
                    Text(stringResource(R.string.dialog_volkey_btn_accessibility))
                }
            }
        },
        dismissButton = {
            TextButton(
                onClick = onDismiss,
                modifier = Modifier.tvFocusRing(CircleShape)
            ) {
                Text(stringResource(R.string.action_cancel))
            }
        }
    )
}

@Composable
fun LanguagePickerDialog(
    selectedLanguage: AppLanguage,
    onSelect: (AppLanguage) -> Unit,
    onDismiss: () -> Unit
) {
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text(stringResource(R.string.language_title)) },
        text = {
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .verticalScroll(rememberScrollState()),
                verticalArrangement = Arrangement.spacedBy(4.dp)
            ) {
                AppLanguage.entries.forEach { lang ->
                    val selected = lang == selectedLanguage
                    val label = lang.nativeLabel ?: stringResource(R.string.language_system)
                    Row(
                        modifier = Modifier
                            .fillMaxWidth()
                            .tvFocusRing(
                                shape = RoundedCornerShape(14.dp),
                                scaleOnFocus = 1f,
                                focusedTintAlpha = 0.08f
                            )
                            .clip(RoundedCornerShape(14.dp))
                            .clickable { onSelect(lang) }
                            .padding(horizontal = 8.dp, vertical = 10.dp),
                        verticalAlignment = Alignment.CenterVertically,
                        horizontalArrangement = Arrangement.spacedBy(10.dp)
                    ) {
                        RadioButton(
                            selected = selected,
                            onClick = null
                        )
                        Text(
                            text = label,
                            style = MaterialTheme.typography.bodyLarge,
                            fontWeight = if (selected) FontWeight.SemiBold else FontWeight.Normal,
                            color = if (selected) MaterialTheme.colorScheme.primary
                            else MaterialTheme.colorScheme.onSurface
                        )
                    }
                }
            }
        },
        confirmButton = {
            TextButton(
                onClick = onDismiss,
                modifier = Modifier.tvFocusRing(CircleShape)
            ) {
                Text(stringResource(R.string.action_cancel))
            }
        }
    )
}

@Composable
fun DiagnosticsLogDialog(
    logs: String,
    onRefresh: () -> Unit,
    onDismiss: () -> Unit
) {
    val clipboard = LocalClipboardManager.current
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text(stringResource(R.string.dialog_logs_title)) },
        text = {
            Surface(
                shape = RoundedCornerShape(14.dp),
                color = MaterialTheme.colorScheme.surfaceContainerLowest,
                modifier = Modifier
                    .fillMaxWidth()
                    .heightIn(min = 180.dp, max = 380.dp)
            ) {
                val scroll = rememberScrollState()
                Text(
                    text = logs.ifBlank { stringResource(R.string.dialog_logs_empty) },
                    style = MaterialTheme.typography.bodySmall,
                    fontFamily = FontFamily.Monospace,
                    modifier = Modifier
                        .padding(12.dp)
                        .verticalScroll(scroll)
                )
            }
        },
        confirmButton = {
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                FilledTonalButton(
                    onClick = {
                        if (logs.isNotBlank()) clipboard.setText(AnnotatedString(logs))
                    },
                    modifier = Modifier.tvFocusRing(CircleShape)
                ) {
                    Text(stringResource(R.string.action_copy))
                }
                FilledTonalButton(
                    onClick = onRefresh,
                    modifier = Modifier.tvFocusRing(CircleShape)
                ) {
                    Text(stringResource(R.string.action_refresh))
                }
                Button(
                    onClick = onDismiss,
                    modifier = Modifier.tvFocusRing(CircleShape)
                ) {
                    Text(stringResource(R.string.action_close))
                }
            }
        }
    )
}
