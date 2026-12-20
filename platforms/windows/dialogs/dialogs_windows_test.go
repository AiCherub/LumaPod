// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package dialogs

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"lumapod/core/api"
	"lumapod/windows/i18n"
	"lumapod/windows/internal/fluent"
)

func TestFluentDialogStyleTokens(t *testing.T) {
	dark := fluent.Palette(false)
	ds := makeFluentDialogStyle(dark, false)
	if ds.windowBg.A != 255 || ds.cardBg.A != 255 || ds.inputBg.A != 255 || ds.inputFocusBg.A != 255 {
		t.Fatalf("solid dark style should have opaque surfaces: %+v", ds)
	}
	// Light sky-blue dark-mode accent (#60cdff) requires dark foreground text.
	if ds.primText.R > 0x40 || ds.primText.G > 0x40 || ds.primText.B > 0x40 {
		t.Fatalf("dark accent primary button text should be dark, got %+v", ds.primText)
	}

	dsAcrylic := makeFluentDialogStyle(dark, true)
	if dsAcrylic.windowBg.A != 28 {
		t.Fatalf("acrylic dark windowBg alpha = %d, want 28", dsAcrylic.windowBg.A)
	}

	light := fluent.Palette(true)
	ls := makeFluentDialogStyle(light, false)
	// Deep blue light-mode accent (#0067c0) requires white foreground text.
	if ls.primText != (color.NRGBA{0xFF, 0xFF, 0xFF, 0xFF}) {
		t.Fatalf("light accent primary button text = %+v, want white", ls.primText)
	}

	hc := fluent.Palette(false)
	hc.HighContrast = true
	hc.Transparent = false
	hcs := makeFluentDialogStyle(hc, true)
	if hcs.windowBg != hc.Background || hcs.cardBg != hc.Background || hcs.inputBorder != hc.Border {
		t.Fatalf("high contrast style did not preserve system colors: %+v", hcs)
	}
}

func TestMessageDialogLayoutAndRender(t *testing.T) {
	origPref := i18n.Preference()
	t.Cleanup(func() { i18n.SetPreference(origPref) })

	locales := []string{api.LocaleZhHans, api.LocaleZhHant, api.LocaleJa, api.LocaleKo, api.LocaleEn}
	for _, loc := range locales {
		i18n.SetPreference(loc)
		cat := i18n.T()
		for _, scale := range []float64{1, 1.25, 1.5, 2} {
			l := buildMessageLayout(scale, cat.SoundGlowGuideTitle, cat.SoundGlowGuideBody)
			if l.width <= 0 || l.height <= 0 {
				t.Fatalf("locale %s scale %.2f: invalid size %dx%d", loc, scale, l.width, l.height)
			}
			if !l.okRect.In(l.footerRect) {
				t.Fatalf("locale %s scale %.2f: okRect %v not inside footerRect %v", loc, scale, l.okRect, l.footerRect)
			}
			if l.badgeRect.Overlaps(l.titleRect) || l.badgeRect.Overlaps(l.bodyRect) {
				t.Fatalf("locale %s scale %.2f: badge overlaps text", loc, scale)
			}
			if l.titleRect.Max.Y > l.bodyRect.Min.Y {
				t.Fatalf("locale %s scale %.2f: title overlaps body", loc, scale)
			}
			if l.hitTest(l.okRect.Min.Add(image.Pt(l.px(8), l.px(8)))) != msgHoverOK {
				t.Fatalf("locale %s scale %.2f: expected OK hit", loc, scale)
			}
			if l.hitTest(image.Pt(1, 1)) != msgHoverNone {
				t.Fatalf("locale %s scale %.2f: expected no hit at corner", loc, scale)
			}
		}
	}

	// Ultra-long message triggers scrollable viewport while keeping footer pinned.
	longBody := strings.Repeat("Connection error details line for wrapping and scrolling.\n\n", 30)
	l := buildMessageLayout(1.25, "Long Error", longBody)
	if l.maxScroll() <= 0 {
		t.Fatalf("expected positive maxScroll for long message, got %d", l.maxScroll())
	}
	if l.footerRect.Max.Y != l.height || l.footerRect.Min.Y != l.viewportH {
		t.Fatalf("footer not pinned at bottom: viewportH=%d footer=%v height=%d", l.viewportH, l.footerRect, l.height)
	}

	// Render both Info and Error in dark, light, and high-contrast themes.
	themes := []fluent.Theme{
		fluent.Palette(false),
		fluent.Palette(true),
		func() fluent.Theme {
			hc := fluent.Palette(false)
			hc.HighContrast = true
			return hc
		}(),
	}
	c := fluent.NewCanvas(l.width, l.height, l.scale)
	if c == nil {
		t.Fatal("NewCanvas returned nil")
	}
	defer c.Close()
	for _, th := range themes {
		for _, kind := range []messageKind{messageInfo, messageError} {
			l.scroll = l.maxScroll() / 2
			renderMessageDialog(c, l, th, false, kind, "Title", longBody, "OK", msgHoverOK, msgHoverNone, true)
			renderMessageDialog(c, l, th, true, kind, "Title", longBody, "OK", msgHoverNone, msgHoverOK, false)
		}
	}
}

func TestFormDialogLayoutsAndRender(t *testing.T) {
	origPref := i18n.Preference()
	t.Cleanup(func() { i18n.SetPreference(origPref) })

	locales := []string{api.LocaleZhHans, api.LocaleZhHant, api.LocaleJa, api.LocaleKo, api.LocaleEn}
	for _, loc := range locales {
		i18n.SetPreference(loc)
		cat := i18n.T()
		specs := []struct {
			name   string
			spec   formSpec
			errMsg string
		}{
			{"addDevice", addDeviceFormSpec(cat, nil), cat.AddDeviceErrPort},
			{"pairingPIN", pairingFormSpec(cat, "pin", "Living Room HomePod", nil), ""},
			{"pairingPass", pairingFormSpec(cat, "password", "Living Room HomePod", nil), ""},
			{"latency", latencyFormSpec(cat, 500, nil), cat.LatencyDialogErrRange},
		}

		for _, tc := range specs {
			for _, scale := range []float64{1, 1.25, 1.5, 2} {
				plain := buildFormLayout(scale, tc.spec, "")
				if plain.width <= 0 || plain.height <= 0 {
					t.Fatalf("%s/%s scale %.2f: invalid size", loc, tc.name, scale)
				}
				if !plain.okRect.In(plain.footerRect) || !plain.cancelRect.In(plain.footerRect) {
					t.Fatalf("%s/%s scale %.2f: buttons outside footer", loc, tc.name, scale)
				}
				if plain.okRect.Overlaps(plain.cancelRect) {
					t.Fatalf("%s/%s scale %.2f: OK and Cancel buttons overlap", loc, tc.name, scale)
				}
				if plain.cardRect.Max.Y >= plain.footerRect.Min.Y {
					t.Fatalf("%s/%s scale %.2f: card overlaps footer", loc, tc.name, scale)
				}
				if !plain.errorRect.Empty() {
					t.Fatalf("%s/%s scale %.2f: unexpected errorRect without error message", loc, tc.name, scale)
				}

				for i, fl := range plain.fields {
					if !fl.boxRect.In(plain.cardRect) {
						t.Fatalf("%s/%s scale %.2f: field %d box %v outside card %v", loc, tc.name, scale, i, fl.boxRect, plain.cardRect)
					}
					if !fl.editRect.In(fl.boxRect) {
						t.Fatalf("%s/%s scale %.2f: field %d edit %v outside box %v", loc, tc.name, scale, i, fl.editRect, fl.boxRect)
					}
					if !fl.labelRect.Empty() && fl.labelRect.Overlaps(fl.boxRect) {
						t.Fatalf("%s/%s scale %.2f: field %d label overlaps box", loc, tc.name, scale, i)
					}
					if hit := plain.hitTest(fl.boxRect.Min.Add(image.Pt(2, 2))); hit != formTargetFieldBase+formTarget(i) {
						t.Fatalf("%s/%s scale %.2f: field %d hit = %d", loc, tc.name, scale, i, hit)
					}
				}
				// Verify two-column row fields do not overlap each other (AddDevice port & password).
				if len(plain.fields) == 4 && plain.fields[2].boxRect.Overlaps(plain.fields[3].boxRect) {
					t.Fatalf("%s/%s scale %.2f: port and password boxes overlap", loc, tc.name, scale)
				}
				if plain.hitTest(plain.okRect.Min.Add(image.Pt(4, 4))) != formTargetOK {
					t.Fatalf("%s/%s scale %.2f: OK hit failed", loc, tc.name, scale)
				}
				if plain.hitTest(plain.cancelRect.Min.Add(image.Pt(4, 4))) != formTargetCancel {
					t.Fatalf("%s/%s scale %.2f: Cancel hit failed", loc, tc.name, scale)
				}

				if tc.errMsg != "" {
					withErr := buildFormLayout(scale, tc.spec, tc.errMsg)
					if withErr.errorRect.Empty() || withErr.height <= plain.height {
						t.Fatalf("%s/%s scale %.2f: expected error bar to expand height", loc, tc.name, scale)
					}
					if withErr.errorRect.Min.Y <= withErr.cardRect.Max.Y || withErr.errorRect.Max.Y >= withErr.footerRect.Min.Y {
						t.Fatalf("%s/%s scale %.2f: errorRect %v misplaced between card %v and footer %v",
							loc, tc.name, scale, withErr.errorRect, withErr.cardRect, withErr.footerRect)
					}
				}
			}
		}
	}

	// Render AddDevice with inline error and Latency form across themes.
	i18n.SetPreference(api.LocaleZhHans)
	cat := i18n.T()
	spec := addDeviceFormSpec(cat, nil)
	l := buildFormLayout(1.25, spec, cat.AddDeviceErrPort)
	c := fluent.NewCanvas(l.width, l.height, l.scale)
	if c == nil {
		t.Fatal("NewCanvas returned nil")
	}
	defer c.Close()
	for _, light := range []bool{false, true} {
		th := fluent.Palette(light)
		renderFormDialog(c, l, spec, th, formTargetOK, formTargetNone, formTargetCancel, 2, 2, cat.AddDeviceErrPort)
		th.HighContrast = true
		renderFormDialog(c, l, spec, th, formTargetFieldBase, formTargetOK, formTargetOK, 0, 2, cat.AddDeviceErrPort)
	}
}

func TestFormDialogValidation(t *testing.T) {
	origPref := i18n.Preference()
	t.Cleanup(func() { i18n.SetPreference(origPref) })
	i18n.SetPreference(api.LocaleEn)
	cat := i18n.T()

	// AddDevice validation
	if _, idx, msg, ok := validateAddDeviceValues([]string{"   ", "Living", "7000", ""}, cat); ok || idx != 0 || msg != cat.AddDeviceErrHost {
		t.Fatalf("empty host = (%d, %q, %v), want (0, %q, false)", idx, msg, ok, cat.AddDeviceErrHost)
	}
	if _, idx, msg, ok := validateAddDeviceValues([]string{"192.168.1.50", "Living", "70000", ""}, cat); ok || idx != 2 || msg != cat.AddDeviceErrPort {
		t.Fatalf("invalid port = (%d, %q, %v), want (2, %q, false)", idx, msg, ok, cat.AddDeviceErrPort)
	}
	in, idx, msg, ok := validateAddDeviceValues([]string{" 192.168.1.50 ", " Living Room ", "", "s3cr3t "}, cat)
	if !ok || idx != -1 || msg != "" || in.Host != "192.168.1.50" || in.Name != "Living Room" || in.Port != 7000 || in.Password != "s3cr3t " {
		t.Fatalf("valid default port = (%+v, %d, %q, %v)", in, idx, msg, ok)
	}
	in, _, _, ok = validateAddDeviceValues([]string{"homepod.local", "", "5000", ""}, cat)
	if !ok || in.Port != 5000 {
		t.Fatalf("valid custom port = (%+v, %v)", in, ok)
	}

	// Latency validation
	if _, msg, ok := validateLatencyValue("19", cat); ok || msg != cat.LatencyDialogErrRange {
		t.Fatalf("latency 19 should fail, got (%q, %v)", msg, ok)
	}
	if _, msg, ok := validateLatencyValue("2001", cat); ok || msg != cat.LatencyDialogErrRange {
		t.Fatalf("latency 2001 should fail, got (%q, %v)", msg, ok)
	}
	if _, msg, ok := validateLatencyValue("abc", cat); ok || msg != cat.LatencyDialogErrRange {
		t.Fatalf("latency abc should fail, got (%q, %v)", msg, ok)
	}
	if v, msg, ok := validateLatencyValue(" 20 ", cat); !ok || msg != "" || v != 20 {
		t.Fatalf("latency 20 = (%d, %q, %v)", v, msg, ok)
	}
	if v, msg, ok := validateLatencyValue("2000", cat); !ok || msg != "" || v != 2000 {
		t.Fatalf("latency 2000 = (%d, %q, %v)", v, msg, ok)
	}

	// Latency default clamping when initialMS is out of range
	latSpec := latencyFormSpec(cat, 5, nil)
	if latSpec.fields[0].initial != "700" {
		t.Fatalf("out-of-range initialMS defaulted to %q, want 700", latSpec.fields[0].initial)
	}

	// Pairing validation & password flag
	var pinOut string
	pinSpec := pairingFormSpec(cat, "pin", "Bedroom", &pinOut)
	if pinSpec.fields[0].password {
		t.Fatal("PIN pairing field should not be password-masked")
	}
	if idx, _, ok := pinSpec.validate([]string{"   "}); ok || idx != 0 {
		t.Fatalf("empty PIN should fail with field 0, got (%d, %v)", idx, ok)
	}
	if _, _, ok := pinSpec.validate([]string{" 4829 "}); !ok || pinOut != "4829" {
		t.Fatalf("valid PIN = (%q, %v), want (4829, true)", pinOut, ok)
	}
	passSpec := pairingFormSpec(cat, "password", "Bedroom", nil)
	if !passSpec.fields[0].password {
		t.Fatal("password pairing field should be password-masked")
	}
}
