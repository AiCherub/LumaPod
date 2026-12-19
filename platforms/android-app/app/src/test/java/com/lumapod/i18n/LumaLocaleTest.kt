// SPDX-License-Identifier: GPL-3.0-only
package com.lumapod.i18n

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import java.io.File
import javax.xml.parsers.DocumentBuilderFactory

class LumaLocaleTest {

    @Test
    fun normalizeTagMapsAllSupportedVariants() {
        assertEquals("zh-Hans", LumaLocale.normalizeTag("zh-CN"))
        assertEquals("zh-Hans", LumaLocale.normalizeTag("zh_SG"))
        assertEquals("zh-Hans", LumaLocale.normalizeTag("zh-Hans-CN"))
        assertEquals("zh-Hans", LumaLocale.normalizeTag("zh"))
        assertEquals("zh-Hant", LumaLocale.normalizeTag("zh-TW"))
        assertEquals("zh-Hant", LumaLocale.normalizeTag("zh_HK"))
        assertEquals("zh-Hant", LumaLocale.normalizeTag("zh-MO"))
        assertEquals("zh-Hant", LumaLocale.normalizeTag("zh-Hant-TW"))
        assertEquals("ja", LumaLocale.normalizeTag("ja-JP"))
        assertEquals("ko", LumaLocale.normalizeTag("ko_KR"))
        assertEquals("en", LumaLocale.normalizeTag("en-US"))
        assertEquals("en", LumaLocale.normalizeTag("de-DE"))
        assertEquals("en", LumaLocale.normalizeTag(""))
    }

    @Test
    fun appLanguageRoundTrip() {
        assertEquals(AppLanguage.SYSTEM, AppLanguage.fromTag(""))
        assertEquals(AppLanguage.ZH_HANS, AppLanguage.fromTag("zh-Hans"))
        assertEquals(AppLanguage.ZH_HANT, AppLanguage.fromTag("zh-TW"))
        assertEquals(AppLanguage.JA, AppLanguage.fromTag("ja-JP"))
        assertEquals(AppLanguage.KO, AppLanguage.fromTag("ko-KR"))
        assertEquals(AppLanguage.EN, AppLanguage.fromTag("en"))
    }

    @Test
    fun allFiveLocaleStringResourcesMatchKeysAndPlaceholders() {
        val resRoot = locateResDir()
        val baseEntries = parseStrings(File(resRoot, "values/strings.xml"))
        assertTrue("Base strings.xml must not be empty", baseEntries.size > 100)

        val translatableBase = baseEntries.filterValues { it.translatable }
        val localeDirs = listOf(
            "values-b+zh+Hans",
            "values-b+zh+Hant",
            "values-ja",
            "values-ko"
        )
        val placeholderRegex = Regex("%(\\d+\\$)?[sd]")

        for (dir in localeDirs) {
            val file = File(resRoot, "$dir/strings.xml")
            assertTrue("Missing $dir/strings.xml", file.isFile)
            val entries = parseStrings(file)

            val missing = translatableBase.keys - entries.keys
            val extra = entries.keys - translatableBase.keys
            assertEquals("Missing keys in $dir", emptySet<String>(), missing)
            assertEquals("Unexpected extra keys in $dir", emptySet<String>(), extra)

            for ((key, baseItem) in translatableBase) {
                val localized = entries.getValue(key)
                assertTrue("Empty value for $key in $dir", localized.value.isNotBlank())
                val basePlaceholders = placeholderRegex.findAll(baseItem.value).map { it.value }.toSet()
                val locPlaceholders = placeholderRegex.findAll(localized.value).map { it.value }.toSet()
                assertEquals(
                    "Placeholder mismatch for $key in $dir",
                    basePlaceholders,
                    locPlaceholders
                )
            }
        }
    }

    private data class StringEntry(val value: String, val translatable: Boolean)

    private fun parseStrings(file: File): Map<String, StringEntry> {
        val doc = DocumentBuilderFactory.newInstance().newDocumentBuilder().parse(file)
        val nodes = doc.getElementsByTagName("string")
        val out = LinkedHashMap<String, StringEntry>()
        for (i in 0 until nodes.length) {
            val el = nodes.item(i)
            val attrs = el.attributes
            val name = attrs.getNamedItem("name").nodeValue
            val translatable = attrs.getNamedItem("translatable")?.nodeValue != "false"
            out[name] = StringEntry(el.textContent, translatable)
        }
        return out
    }

    private fun locateResDir(): File {
        val candidates = listOf(
            File("src/main/res"),
            File("app/src/main/res"),
            File("platforms/android-app/app/src/main/res")
        )
        return candidates.firstOrNull { it.isDirectory }
            ?: error("Could not locate res directory from ${File(".").absolutePath}")
    }
}
