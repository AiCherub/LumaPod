// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.ui.screens

import android.content.Intent
import android.net.Uri
import androidx.activity.compose.BackHandler
import androidx.compose.foundation.Image
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilledTonalButton
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.TopAppBarDefaults
import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalClipboardManager
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.withStyle
import androidx.compose.ui.unit.dp
import com.lumapod.BuildConfig
import com.lumapod.R
import com.lumapod.ui.components.LumaIcons
import com.lumapod.ui.theme.tvFocusRing
import kotlinx.coroutines.launch

private const val PROJECT_URL = "https://github.com/AiCherub/LumaPod"
private const val AUTHOR_NAME = "Cherub"

private fun formatVersionBadge(versionName: String): String {
    val trimmed = versionName.trim().ifEmpty { "1.1.0" }
    val withPrefix = when {
        trimmed.startsWith("v") -> trimmed
        trimmed.startsWith("V") -> "v${trimmed.substring(1)}"
        else -> "v$trimmed"
    }
    return if (withPrefix.endsWith("-Android")) withPrefix else "$withPrefix-Android"
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun AboutScreen(
    onBack: () -> Unit
) {
    val context = LocalContext.current
    val clipboard = LocalClipboardManager.current
    val snackbarHostState = remember { SnackbarHostState() }
    val scope = rememberCoroutineScope()

    BackHandler(onBack = onBack)

    fun openProjectUrl(url: String) {
        try {
            val intent = Intent(Intent.ACTION_VIEW, Uri.parse(url))
                .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
            context.startActivity(intent)
        } catch (_: Exception) {
            clipboard.setText(AnnotatedString(url))
            scope.launch {
                snackbarHostState.showSnackbar(context.getString(R.string.about_no_browser_copied))
            }
        }
    }

    Scaffold(
        topBar = {
            TopAppBar(
                title = {
                    Text(
                        text = stringResource(R.string.about_title),
                        style = MaterialTheme.typography.titleLarge,
                        fontWeight = FontWeight.SemiBold
                    )
                },
                navigationIcon = {
                    IconButton(
                        onClick = onBack,
                        modifier = Modifier
                            .padding(start = 4.dp)
                            .tvFocusRing(CircleShape, scaleOnFocus = 1f)
                    ) {
                        Icon(
                            imageVector = Icons.AutoMirrored.Rounded.ArrowBack,
                            contentDescription = stringResource(R.string.action_back)
                        )
                    }
                },
                colors = TopAppBarDefaults.topAppBarColors(
                    containerColor = MaterialTheme.colorScheme.surface
                )
            )
        },
        snackbarHost = { SnackbarHost(snackbarHostState) }
    ) { innerPadding ->
        Box(
            modifier = Modifier
                .fillMaxSize()
                .padding(innerPadding),
            contentAlignment = Alignment.TopCenter
        ) {
            Column(
                modifier = Modifier
                    .widthIn(max = 680.dp)
                    .fillMaxWidth()
                    .verticalScroll(rememberScrollState())
                    .padding(horizontal = 20.dp, vertical = 16.dp),
                verticalArrangement = Arrangement.spacedBy(16.dp)
            ) {
                // App Identity & Short Intro Card
                Card(
                    shape = RoundedCornerShape(24.dp),
                    colors = CardDefaults.cardColors(
                        containerColor = MaterialTheme.colorScheme.surfaceContainerLow
                    ),
                    modifier = Modifier.fillMaxWidth()
                ) {
                    Column(
                        modifier = Modifier
                            .fillMaxWidth()
                            .padding(horizontal = 24.dp, vertical = 24.dp),
                        horizontalAlignment = Alignment.CenterHorizontally,
                        verticalArrangement = Arrangement.spacedBy(10.dp)
                    ) {
                        Image(
                            painter = painterResource(R.drawable.icon),
                            contentDescription = "LumaPod",
                            modifier = Modifier.size(64.dp)
                        )
                        Text(
                            text = "LumaPod",
                            style = MaterialTheme.typography.headlineSmall,
                            fontWeight = FontWeight.Bold
                        )
                        Surface(
                            shape = CircleShape,
                            color = MaterialTheme.colorScheme.primaryContainer
                        ) {
                            Text(
                                text = formatVersionBadge(BuildConfig.VERSION_NAME),
                                style = MaterialTheme.typography.labelMedium,
                                color = MaterialTheme.colorScheme.onPrimaryContainer,
                                modifier = Modifier.padding(horizontal = 12.dp, vertical = 4.dp)
                            )
                        }
                        Spacer(Modifier.height(2.dp))
                        Text(
                            text = stringResource(R.string.about_intro),
                            style = MaterialTheme.typography.bodyMedium,
                            color = MaterialTheme.colorScheme.onSurfaceVariant,
                            textAlign = TextAlign.Center
                        )
                    }
                }

                // Program Metadata Card
                Card(
                    shape = RoundedCornerShape(22.dp),
                    colors = CardDefaults.cardColors(
                        containerColor = MaterialTheme.colorScheme.surfaceContainerLow
                    ),
                    modifier = Modifier.fillMaxWidth()
                ) {
                    Column(
                        modifier = Modifier
                            .fillMaxWidth()
                            .padding(4.dp)
                    ) {
                        AboutInfoRow(
                            label = stringResource(R.string.about_author_label),
                            value = AUTHOR_NAME
                        )
                        HorizontalDivider(modifier = Modifier.padding(horizontal = 12.dp))
                        Row(
                            modifier = Modifier
                                .fillMaxWidth()
                                .tvFocusRing(
                                    shape = RoundedCornerShape(18.dp),
                                    scaleOnFocus = 1f,
                                    focusedTintAlpha = 0.08f
                                )
                                .clip(RoundedCornerShape(18.dp))
                                .clickable { openProjectUrl(PROJECT_URL) }
                                .padding(horizontal = 12.dp, vertical = 14.dp),
                            verticalAlignment = Alignment.CenterVertically
                        ) {
                            Column(modifier = Modifier.weight(1f)) {
                                Text(
                                    text = stringResource(R.string.about_repo_label),
                                    style = MaterialTheme.typography.labelMedium,
                                    color = MaterialTheme.colorScheme.onSurfaceVariant
                                )
                                Spacer(Modifier.height(2.dp))
                                Text(
                                    text = PROJECT_URL,
                                    style = MaterialTheme.typography.bodyLarge,
                                    color = MaterialTheme.colorScheme.primary
                                )
                            }
                            Spacer(Modifier.width(8.dp))
                            FilledTonalButton(
                                onClick = {
                                    clipboard.setText(AnnotatedString(PROJECT_URL))
                                    scope.launch {
                                        snackbarHostState.showSnackbar(context.getString(R.string.about_copied_link))
                                    }
                                },
                                contentPadding = PaddingValues(horizontal = 12.dp, vertical = 6.dp),
                                modifier = Modifier.tvFocusRing(CircleShape, scaleOnFocus = 1f)
                            ) {
                                Text(stringResource(R.string.action_copy))
                            }
                            Spacer(Modifier.width(6.dp))
                            Icon(
                                imageVector = LumaIcons.OpenInNew,
                                contentDescription = stringResource(R.string.about_cd_open_link),
                                tint = MaterialTheme.colorScheme.onSurfaceVariant,
                                modifier = Modifier.size(18.dp)
                            )
                        }
                        HorizontalDivider(modifier = Modifier.padding(horizontal = 12.dp))
                        AboutInfoRow(
                            label = stringResource(R.string.about_build_time_label),
                            value = BuildConfig.BUILD_TIME
                        )
                        HorizontalDivider(modifier = Modifier.padding(horizontal = 12.dp))
                        AboutInfoRow(
                            label = stringResource(R.string.about_license_label),
                            value = "GPL-3.0-only"
                        )
                    }
                }

                SettingsGroup(title = stringResource(R.string.about_open_source_group)) {
                    openSourceProjects.forEachIndexed { index, project ->
                        if (index > 0) HorizontalDivider(Modifier.padding(horizontal = 12.dp))
                        OpenSourceRow(project) { openProjectUrl(project.url) }
                    }
                }
            }
        }
    }
}

@Composable
private fun OpenSourceRow(project: OpenSourceProject, onClick: () -> Unit) {
    val shape = RoundedCornerShape(18.dp)
    val colors = MaterialTheme.colorScheme
    val typography = MaterialTheme.typography
    val authorText = project.authorRes?.let { stringResource(it) } ?: project.author
    val usageText = stringResource(project.usageRes)
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .tvFocusRing(shape, scaleOnFocus = 1f, focusedTintAlpha = 0.08f)
            .clip(shape)
            .clickable(onClickLabel = stringResource(R.string.about_click_open_project), onClick = onClick)
            .padding(horizontal = 12.dp, vertical = 14.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(12.dp)
    ) {
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(3.dp)) {
            Text(
                text = buildAnnotatedString {
                    append(project.name)
                    withStyle(typography.bodySmall.toSpanStyle().copy(color = colors.onSurfaceVariant)) {
                        append("  ·  $authorText")
                    }
                },
                style = typography.titleSmall
            )
            Text(usageText, style = typography.bodyMedium, color = colors.onSurfaceVariant)
            Text(project.url, style = typography.bodySmall, color = colors.primary)
        }
        Icon(
            imageVector = LumaIcons.OpenInNew,
            contentDescription = null,
            tint = colors.onSurfaceVariant,
            modifier = Modifier.size(18.dp)
        )
    }
}

@Composable
private fun AboutInfoRow(
    label: String,
    value: String
) {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .padding(horizontal = 12.dp, vertical = 14.dp)
    ) {
        Text(
            text = label,
            style = MaterialTheme.typography.labelMedium,
            color = MaterialTheme.colorScheme.onSurfaceVariant
        )
        Spacer(Modifier.height(2.dp))
        Text(
            text = value,
            style = MaterialTheme.typography.bodyLarge,
            color = MaterialTheme.colorScheme.onSurface
        )
    }
}
