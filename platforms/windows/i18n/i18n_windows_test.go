// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package i18n

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"lumapod/core/api"
)

func TestAllCatalogsComplete(t *testing.T) {
	locales := []string{
		api.LocaleZhHans,
		api.LocaleZhHant,
		api.LocaleJa,
		api.LocaleKo,
		api.LocaleEn,
	}
	expectedProjects := []string{
		"saundo", "airplay2-sender-cpp", "pyatv", "AirFlash",
		"now-playing-service", "TaskbarLyrics", "Go", "hashicorp/mdns",
		"miekg/dns", "golang.org/x/crypto", "golang.org/x/image",
		"golang.org/x/net", "golang.org/x/sys",
	}

	for _, loc := range locales {
		cat := CatalogFor(loc)
		if cat == nil {
			t.Fatalf("missing catalog for %s", loc)
		}
		v := reflect.ValueOf(*cat)
		typ := v.Type()
		for i := 0; i < v.NumField(); i++ {
			f := v.Field(i)
			name := typ.Field(i).Name
			switch f.Kind() {
			case reflect.String:
				if strings.TrimSpace(f.String()) == "" {
					t.Errorf("locale %s: empty string field %s", loc, name)
				}
			case reflect.Map:
				if f.Len() != len(expectedProjects) {
					t.Errorf("locale %s: %s has %d entries, want %d", loc, name, f.Len(), len(expectedProjects))
				}
			}
		}
		for _, proj := range expectedProjects {
			credit, ok := cat.OpenSourceCredits[proj]
			if !ok {
				t.Errorf("locale %s: missing OpenSourceCredits[%q]", loc, proj)
				continue
			}
			if strings.TrimSpace(credit.Author) == "" || strings.TrimSpace(credit.Usage) == "" {
				t.Errorf("locale %s: incomplete OpenSourceCredits[%q] = %+v", loc, proj, credit)
			}
		}
	}
}

func TestPreferenceResolutionAndPresets(t *testing.T) {
	origDetect := detectOSLocale
	origPref := Preference()
	t.Cleanup(func() {
		stateMu.Lock()
		detectOSLocale = origDetect
		stateMu.Unlock()
		SetPreference(origPref)
	})

	stateMu.Lock()
	detectOSLocale = func() string { return "ja-JP" }
	stateMu.Unlock()

	if got := SetPreference(PrefSystem); got != api.LocaleJa {
		t.Fatalf("SetPreference(system) = %q, want %q", got, api.LocaleJa)
	}
	if Preference() != PrefSystem || Locale() != api.LocaleJa {
		t.Fatalf("state = (%q, %q), want (%q, %q)", Preference(), Locale(), PrefSystem, api.LocaleJa)
	}
	if got := UIFont(); got != "Yu Gothic UI" {
		t.Fatalf("UIFont() for ja = %q, want Yu Gothic UI", got)
	}
	if p, ok := FindPresetByID("aurora"); !ok || p.Name != "オーロラ" {
		t.Fatalf("ja aurora preset = (%+v, %v), want オーロラ", p, ok)
	}

	// Changing OS locale updates active locale when following system.
	stateMu.Lock()
	detectOSLocale = func() string { return "ko-KR" }
	stateMu.Unlock()
	if !RefreshSystemLocale() || Locale() != api.LocaleKo {
		t.Fatalf("RefreshSystemLocale did not switch to ko: %q", Locale())
	}
	if got := UIFont(); got != "Malgun Gothic" {
		t.Fatalf("UIFont() for ko = %q, want Malgun Gothic", got)
	}

	// Explicit override ignores OS locale refresh.
	if got := SetPreference("zh-TW"); got != api.LocaleZhHant {
		t.Fatalf("SetPreference(zh-TW) = %q, want %q", got, api.LocaleZhHant)
	}
	if RefreshSystemLocale() || Locale() != api.LocaleZhHant {
		t.Fatalf("RefreshSystemLocale should not override explicit preference: %q", Locale())
	}
	if got := UIFont(); got != "Microsoft JhengHei UI" {
		t.Fatalf("UIFont() for zh-Hant = %q, want Microsoft JhengHei UI", got)
	}

	// ReadSavedPreference from luma_config.json.
	dir := t.TempDir()
	if got := ReadSavedPreference(dir); got != PrefSystem {
		t.Fatalf("missing file preference = %q, want empty", got)
	}
	if err := os.WriteFile(filepath.Join(dir, "luma_config.json"), []byte(`{"language":"en-US"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := Init(dir); got != api.LocaleEn {
		t.Fatalf("Init(dir) = %q, want %q", got, api.LocaleEn)
	}
	if got := UIFont(); got != "Segoe UI" {
		t.Fatalf("UIFont() for en = %q, want Segoe UI", got)
	}
	if p, ok := FindPresetByID("aurora"); !ok || p.Name != "Aurora" {
		t.Fatalf("en aurora preset = (%+v, %v), want Aurora", p, ok)
	}
}

func TestLangIDToTag(t *testing.T) {
	cases := []struct {
		id   uint16
		want string
	}{
		{0x0804, api.LocaleZhHans}, // zh-CN
		{0x1004, api.LocaleZhHans}, // zh-SG
		{0x0404, api.LocaleZhHant}, // zh-TW
		{0x0C04, api.LocaleZhHant}, // zh-HK
		{0x1404, api.LocaleZhHant}, // zh-MO
		{0x0411, api.LocaleJa},     // ja-JP
		{0x0412, api.LocaleKo},     // ko-KR
		{0x0409, api.LocaleEn},     // en-US
		{0x040C, api.LocaleEn},     // fr-FR -> fallback en
	}
	for _, tc := range cases {
		if got := langIDToTag(tc.id); got != tc.want {
			t.Errorf("langIDToTag(0x%04X) = %q, want %q", tc.id, got, tc.want)
		}
	}
}
