// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

// Package i18n provides Windows locale detection, language preference state,
// UI font selection, and localized string catalogs for LumaPod.
package i18n

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"lumapod/core/api"
	"lumapod/windows/internal/fluent"
)

const (
	// PrefSystem means follow the Windows user display language.
	PrefSystem = ""
)

// LanguageOption describes one selectable language in the Windows UI.
type LanguageOption struct {
	Tag         string
	NativeLabel string
}

// SupportedLanguages lists all five supported languages in display order.
var SupportedLanguages = []LanguageOption{
	{Tag: api.LocaleZhHans, NativeLabel: "简体中文"},
	{Tag: api.LocaleZhHant, NativeLabel: "繁體中文"},
	{Tag: api.LocaleJa, NativeLabel: "日本語"},
	{Tag: api.LocaleKo, NativeLabel: "한국어"},
	{Tag: api.LocaleEn, NativeLabel: "English"},
}

var (
	kernel32                      = syscall.NewLazyDLL("kernel32.dll")
	procGetUserPreferredUILangs   = kernel32.NewProc("GetUserPreferredUILanguages")
	procGetUserDefaultLocaleName  = kernel32.NewProc("GetUserDefaultLocaleName")
	procGetUserDefaultUILanguage  = kernel32.NewProc("GetUserDefaultUILanguage")

	stateMu        sync.RWMutex
	activePref     = PrefSystem
	activeLocale   = api.LocaleEn
	initialized    bool
	detectOSLocale = detectWindowsLocale
)

const muiLanguageName = 0x0008

func init() {
	// Ensure a valid locale & font even before Init() is called (e.g. tests).
	SetPreference(PrefSystem)
}

// Init loads any saved language preference from dataDir/luma_config.json and
// resolves the active Windows locale. It returns the resolved locale tag.
func Init(dataDir string) string {
	pref := ReadSavedPreference(dataDir)
	return SetPreference(pref)
}

// ReadSavedPreference reads the persisted "language" field from luma_config.json
// without modifying the file. Returns "" (PrefSystem) if absent or unreadable.
func ReadSavedPreference(dataDir string) string {
	if strings.TrimSpace(dataDir) == "" {
		return PrefSystem
	}
	data, err := os.ReadFile(filepath.Join(dataDir, "luma_config.json"))
	if err != nil {
		return PrefSystem
	}
	var raw struct {
		Language string `json:"language"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return PrefSystem
	}
	return normalizePreference(raw.Language)
}

func normalizePreference(pref string) string {
	if strings.TrimSpace(pref) == "" {
		return PrefSystem
	}
	return api.NormalizeLocale(pref, api.LocaleEn)
}

// SetPreference updates the active language preference ("" for follow system,
// or one of zh-Hans, zh-Hant, ja, ko, en), updates the Fluent UI font, and
// returns the resolved effective locale tag.
func SetPreference(pref string) string {
	normPref := normalizePreference(pref)
	resolved := normPref
	if resolved == PrefSystem {
		resolved = DetectSystemLocale()
	}

	stateMu.Lock()
	activePref = normPref
	activeLocale = resolved
	initialized = true
	stateMu.Unlock()

	fluent.SetUIFont(UIFontForLocale(resolved))
	return resolved
}

// RefreshSystemLocale re-detects the Windows display language when the user's
// preference is "Follow System". It returns true if the resolved locale changed.
func RefreshSystemLocale() bool {
	stateMu.RLock()
	pref := activePref
	prev := activeLocale
	stateMu.RUnlock()

	if pref != PrefSystem {
		return false
	}
	next := DetectSystemLocale()
	if next == prev {
		return false
	}
	stateMu.Lock()
	if activePref == PrefSystem {
		activeLocale = next
		stateMu.Unlock()
		fluent.SetUIFont(UIFontForLocale(next))
		return true
	}
	stateMu.Unlock()
	return false
}

// Preference returns the active user preference ("" for follow system, or a normalized tag).
func Preference() string {
	stateMu.RLock()
	defer stateMu.RUnlock()
	return activePref
}

// Locale returns the resolved effective locale tag (one of zh-Hans, zh-Hant, ja, ko, en).
func Locale() string {
	stateMu.RLock()
	defer stateMu.RUnlock()
	if !initialized {
		return api.LocaleEn
	}
	return activeLocale
}

// UIFont returns the native Windows UI font face for the active locale.
func UIFont() string {
	return UIFontForLocale(Locale())
}

// UIFontForLocale returns the standard Windows 10/11 Fluent UI font face for locale.
func UIFontForLocale(locale string) string {
	switch api.NormalizeLocale(locale, api.LocaleEn) {
	case api.LocaleZhHans:
		return "Microsoft YaHei UI"
	case api.LocaleZhHant:
		return "Microsoft JhengHei UI"
	case api.LocaleJa:
		return "Yu Gothic UI"
	case api.LocaleKo:
		return "Malgun Gothic"
	default:
		return "Segoe UI"
	}
}

// T returns the localized string catalog for the current active locale.
func T() *Catalog {
	return CatalogFor(Locale())
}

// CatalogFor returns the localized string catalog for locale.
func CatalogFor(locale string) *Catalog {
	key := api.NormalizeLocale(locale, api.LocaleEn)
	if cat, ok := catalogs[key]; ok {
		return cat
	}
	return catalogs[api.LocaleEn]
}

// Presets returns all 16 ambient-light presets localized for the active locale.
func Presets() []api.Preset {
	return api.PresetsForLocale(Locale())
}

// FindPresetByID returns the localized preset matching id.
func FindPresetByID(id string) (api.Preset, bool) {
	for _, p := range Presets() {
		if p.ID == id {
			return p, true
		}
	}
	return api.Preset{}, false
}

// DetectSystemLocale queries the Windows user UI display language and normalizes
// it to one of the five supported locales, defaulting to English.
func DetectSystemLocale() string {
	stateMu.RLock()
	fn := detectOSLocale
	stateMu.RUnlock()
	tag := ""
	if fn != nil {
		tag = fn()
	}
	return api.NormalizeLocale(tag, api.LocaleEn)
}

func detectWindowsLocale() string {
	if tag := preferredUILanguageTag(); tag != "" {
		return tag
	}
	if tag := defaultLocaleNameTag(); tag != "" {
		return tag
	}
	if tag := defaultUILanguageIDTag(); tag != "" {
		return tag
	}
	return api.LocaleEn
}

func preferredUILanguageTag() string {
	if procGetUserPreferredUILangs.Find() != nil {
		return ""
	}
	var numLangs uint32
	var bufSize uint32
	r, _, _ := procGetUserPreferredUILangs.Call(
		muiLanguageName,
		uintptr(unsafe.Pointer(&numLangs)),
		0,
		uintptr(unsafe.Pointer(&bufSize)),
	)
	if r == 0 || bufSize == 0 {
		return ""
	}
	buf := make([]uint16, bufSize)
	r, _, _ = procGetUserPreferredUILangs.Call(
		muiLanguageName,
		uintptr(unsafe.Pointer(&numLangs)),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&bufSize)),
	)
	if r == 0 {
		return ""
	}
	// Double-null-terminated multi-string; the first entry is the primary display language.
	return strings.TrimSpace(syscall.UTF16ToString(buf))
}

func defaultLocaleNameTag() string {
	if procGetUserDefaultLocaleName.Find() != nil {
		return ""
	}
	var buf [85]uint16 // LOCALE_NAME_MAX_LENGTH
	r, _, _ := procGetUserDefaultLocaleName.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if r == 0 {
		return ""
	}
	return strings.TrimSpace(syscall.UTF16ToString(buf[:]))
}

func defaultUILanguageIDTag() string {
	if procGetUserDefaultUILanguage.Find() != nil {
		return ""
	}
	langID, _, _ := procGetUserDefaultUILanguage.Call()
	return langIDToTag(uint16(langID))
}

func langIDToTag(langID uint16) string {
	primary := langID & 0x03FF
	sub := langID >> 10
	switch primary {
	case 0x04: // LANG_CHINESE
		switch sub {
		case 0x01, 0x03, 0x05: // TW, HK, MO
			return api.LocaleZhHant
		default:
			return api.LocaleZhHans
		}
	case 0x11: // LANG_JAPANESE
		return api.LocaleJa
	case 0x12: // LANG_KOREAN
		return api.LocaleKo
	case 0x09: // LANG_ENGLISH
		return api.LocaleEn
	default:
		return api.LocaleEn
	}
}
