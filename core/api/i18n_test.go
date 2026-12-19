// SPDX-License-Identifier: GPL-3.0-only
package api

import (
	"strings"
	"testing"

	"lumapod/core/engine/engine"
)

func TestNormalizeLocale(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"", LocaleEn},
		{"zh-CN", LocaleZhHans},
		{"zh_CN.UTF-8", LocaleZhHans},
		{"zh-SG", LocaleZhHans},
		{"zh-Hans-CN", LocaleZhHans},
		{"zh", LocaleZhHans},
		{"zh-TW", LocaleZhHant},
		{"zh_TW", LocaleZhHant},
		{"zh-HK", LocaleZhHant},
		{"zh-MO", LocaleZhHant},
		{"zh-Hant-HK", LocaleZhHant},
		{"ja", LocaleJa},
		{"ja-JP", LocaleJa},
		{"ko", LocaleKo},
		{"ko_KR", LocaleKo},
		{"en", LocaleEn},
		{"en-US", LocaleEn},
		{"fr-FR", LocaleEn},
	}
	for _, tc := range cases {
		if got := NormalizeLocale(tc.in, LocaleEn); got != tc.want {
			t.Errorf("NormalizeLocale(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestPresetsAndErrorsAcrossAllFiveLocales(t *testing.T) {
	locales := []string{LocaleZhHans, LocaleZhHant, LocaleJa, LocaleKo, LocaleEn}
	for _, loc := range locales {
		presets := PresetsForLocale(loc)
		if len(presets) != 16 {
			t.Fatalf("locale %s: expected 16 presets, got %d", loc, len(presets))
		}
		for _, p := range presets {
			if strings.TrimSpace(p.Name) == "" {
				t.Errorf("locale %s: empty preset name for %s", loc, p.ID)
			}
		}

		c, err := NewController(Options{DataDir: t.TempDir(), Locale: loc})
		if err != nil {
			t.Fatal(err)
		}
		if err := c.Connect(""); err == nil || strings.TrimSpace(err.Error()) == "" {
			t.Errorf("locale %s: expected non-empty error for empty device ID", loc)
		}

		msg := formatEngineError(engine.Snapshot{
			ErrorKey:  engine.ErrDeviceOffline,
			ErrorArgs: []string{"Living Room"},
		}, loc)
		if !strings.Contains(msg, "Living Room") {
			t.Errorf("locale %s: expected device name in offline error, got %q", loc, msg)
		}
	}
}

func TestLanguagePreferencePersistence(t *testing.T) {
	dir := t.TempDir()
	c, err := NewController(Options{DataDir: dir, Locale: LocaleEn})
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Language(); got != "" {
		t.Fatalf("initial Language() = %q, want empty", got)
	}
	if err := c.SetLanguage("ja-JP"); err != nil {
		t.Fatalf("SetLanguage(ja-JP) failed: %v", err)
	}
	if got := c.Language(); got != LocaleJa {
		t.Fatalf("Language() = %q, want %q", got, LocaleJa)
	}
	if got := c.Locale(); got != LocaleJa {
		t.Fatalf("Locale() = %q, want %q", got, LocaleJa)
	}

	reloaded, err := NewController(Options{DataDir: dir, Locale: LocaleEn})
	if err != nil {
		t.Fatal(err)
	}
	if got := reloaded.Language(); got != LocaleJa {
		t.Fatalf("reloaded Language() = %q, want %q", got, LocaleJa)
	}
	if err := reloaded.SetLanguage(""); err != nil {
		t.Fatalf("SetLanguage(\"\") failed: %v", err)
	}
	if got := reloaded.Language(); got != "" {
		t.Fatalf("cleared Language() = %q, want empty", got)
	}
}
