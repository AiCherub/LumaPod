// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.ui.screens

import androidx.annotation.StringRes
import com.lumapod.R

internal data class OpenSourceProject(
    val name: String,
    val author: String = "",
    @StringRes val authorRes: Int? = null,
    val url: String,
    @StringRes val usageRes: Int
)

// Android runtime projects and references from THIRD-PARTY-NOTICES.md.
internal val openSourceProjects = listOf(
    OpenSourceProject(
        name = "saundo",
        author = "daikaiyu",
        url = "https://github.com/4202217/saundo",
        usageRes = R.string.oss_usage_saundo
    ),
    OpenSourceProject(
        name = "airplay2-sender-cpp",
        author = "Andreas Wendorf",
        url = "https://github.com/akustikrausch/airplay2-sender-cpp",
        usageRes = R.string.oss_usage_airplay2_cpp
    ),
    OpenSourceProject(
        name = "pyatv",
        author = "Pierre Ståhl",
        url = "https://github.com/postlund/pyatv",
        usageRes = R.string.oss_usage_pyatv
    ),
    OpenSourceProject(
        name = "AirFlash",
        authorRes = R.string.oss_author_airflash,
        url = "https://github.com/Ding-Kyoma/AirFlash",
        usageRes = R.string.oss_usage_airflash
    ),
    OpenSourceProject(
        name = "AndroidX",
        authorRes = R.string.oss_author_aosp,
        url = "https://github.com/androidx/androidx",
        usageRes = R.string.oss_usage_androidx
    ),
    OpenSourceProject(
        name = "Jetpack Compose",
        authorRes = R.string.oss_author_aosp,
        url = "https://developer.android.com/compose",
        usageRes = R.string.oss_usage_compose
    ),
    OpenSourceProject(
        name = "Material Components for Android",
        author = "Google",
        url = "https://github.com/material-components/material-components-android",
        usageRes = R.string.oss_usage_material
    ),
    OpenSourceProject(
        name = "Kotlin",
        author = "JetBrains",
        url = "https://github.com/JetBrains/kotlin",
        usageRes = R.string.oss_usage_kotlin
    ),
    OpenSourceProject(
        name = "kotlinx.coroutines",
        author = "JetBrains",
        url = "https://github.com/Kotlin/kotlinx.coroutines",
        usageRes = R.string.oss_usage_coroutines
    ),
    OpenSourceProject(
        name = "Magisk",
        author = "John Wu (topjohnwu)",
        url = "https://github.com/topjohnwu/Magisk",
        usageRes = R.string.oss_usage_magisk
    ),
    OpenSourceProject(
        name = "Go",
        author = "The Go Authors",
        url = "https://go.dev/",
        usageRes = R.string.oss_usage_go
    ),
    OpenSourceProject(
        name = "hashicorp/mdns",
        author = "HashiCorp / IBM",
        url = "https://github.com/hashicorp/mdns",
        usageRes = R.string.oss_usage_mdns
    ),
    OpenSourceProject(
        name = "miekg/dns",
        authorRes = R.string.oss_author_miekg,
        url = "https://github.com/miekg/dns",
        usageRes = R.string.oss_usage_dns
    ),
    OpenSourceProject(
        name = "golang.org/x/crypto",
        author = "The Go Authors",
        url = "https://pkg.go.dev/golang.org/x/crypto",
        usageRes = R.string.oss_usage_xcrypto
    ),
    OpenSourceProject(
        name = "golang.org/x/image",
        author = "The Go Authors",
        url = "https://pkg.go.dev/golang.org/x/image",
        usageRes = R.string.oss_usage_ximage
    ),
    OpenSourceProject(
        name = "golang.org/x/net",
        author = "The Go Authors",
        url = "https://pkg.go.dev/golang.org/x/net",
        usageRes = R.string.oss_usage_xnet
    ),
    OpenSourceProject(
        name = "golang.org/x/sys",
        author = "The Go Authors",
        url = "https://pkg.go.dev/golang.org/x/sys",
        usageRes = R.string.oss_usage_xsys
    )
)
