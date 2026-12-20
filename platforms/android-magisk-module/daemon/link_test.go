// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/binary"
	"lumapod/core/api"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestScreenPalette(t *testing.T) {
	if screenInterval != 5*time.Second {
		t.Fatal("unexpected interval")
	}
	rgb := make([]byte, screenBytes)
	for _, bad := range [][]byte{nil, rgb[:4]} {
		if _, ok := screenPalette(bad); ok {
			t.Fatal("should reject malformed buffer")
		}
	}
	// Pure black and near-black frames must still produce a valid #000000 palette.
	if colors, ok := screenPalette(rgb); !ok || colors != [3]string{"#000000", "#000000", "#000000"} {
		t.Fatalf("black screen: ok=%v colors=%v", ok, colors)
	}
	for i := range rgb {
		rgb[i] = 10
	}
	if colors, ok := screenPalette(rgb); !ok || colors != [3]string{"#000000", "#000000", "#000000"} {
		t.Fatalf("near-black screen: ok=%v colors=%v", ok, colors)
	}
	clear(rgb)
	// Mostly black frame with a small bright patch must still sample instead of holding stale colors.
	for i := 0; i < len(rgb); i += 3 {
		y := i / 3 / 64
		if y >= 17 && y < 19 {
			rgb[i] = 240
		}
	}
	if colors, ok := screenPalette(rgb); !ok || colors[0] != "#000000" {
		t.Fatalf("dark frame with accent: ok=%v colors=%v", ok, colors)
	}
	// Full-frame solid red stays pure red.
	for i := 0; i < len(rgb); i += 3 {
		rgb[i], rgb[i+1], rgb[i+2] = 240, 0, 0
	}
	if colors, ok := screenPalette(rgb); !ok || colors != [3]string{"#F00000", "#F00000", "#F00000"} {
		t.Fatalf("solid red: ok=%v colors=%v", ok, colors)
	}
	// Multi-color frame extracts all three hues with dominant hue first.
	for i := 0; i < len(rgb); i += 3 {
		x := i / 3 % 64
		if x < 12 {
			rgb[i], rgb[i+1], rgb[i+2] = 0, 220, 0
		} else if x >= 52 {
			rgb[i], rgb[i+1], rgb[i+2] = 0, 0, 200
		}
	}
	colors, ok := screenPalette(rgb)
	if !ok || colors[0] != "#F00000" || colors[1] != "#0000C8" || colors[2] != "#00DC00" {
		t.Fatalf("missing edge colors: ok=%v colors=%v", ok, colors)
	}
}

func TestVolumeLink(t *testing.T) {
	start := time.Unix(0, 0)
	var link volumeLink
	for _, v := range []struct {
		ms, local, remote int
		action            volumeAction
	}{
		{0, 255, 38, unchanged},
		{1, 12, 38, setHomePod},
		{100, 12, 12, unchanged},
		{250, 14, 12, setHomePod},
		{300, 16, 12, setHomePod},
		{450, 14, 14, setHomePod},
		{500, 14, 16, unchanged},
		{700, 14, 13, unchanged},
		{2200, 14, 13, unchanged},
		{2300, 14, 36, setAndroid},
		{2400, 36, 36, unchanged},
		{2500, 0, 36, setHomePod},
		{2600, 0, 0, unchanged},
		{2700, 36, 0, setHomePod},
	} {
		if got := link.step(start.Add(time.Duration(v.ms)*time.Millisecond), v.local, v.remote); got != v.action {
			t.Fatalf("at %d ms action %d, want %d", v.ms, got, v.action)
		}
		if v.action == setAndroid {
			link.local = v.remote
		}
	}
}

func TestRememberScreenModeAndManualPalette(t *testing.T) {
	opts := api.Options{DataDir: t.TempDir()}
	c, err := api.NewController(opts)
	if err != nil {
		t.Fatal(err)
	}
	if err = c.SelectPreset("sunset"); err != nil {
		t.Fatal(err)
	}
	original := c.Snapshot().Colors
	if err = c.SetLightMode(api.LightModeScreen); err != nil {
		t.Fatal(err)
	}
	restored, err := api.NewController(opts)
	if err != nil {
		t.Fatal(err)
	}
	s := restored.Snapshot()
	if s.LightMode != api.LightModeScreen || s.Colors != original || s.ScreenColors != nil {
		t.Fatalf("bad restore: %+v", s)
	}
	if err = restored.SetLightMode(api.LightModeOff); err != nil {
		t.Fatal(err)
	}
	restored.UpdateScreenColors([3]string{"#FF0000", "#00FF00", "#0000FF"})
	s = restored.Snapshot()
	if !s.ScreenBeforeOff || s.LightMode != api.LightModeOff || s.Colors != original {
		t.Fatal("late frame changed manual state")
	}
}

func TestConnectedToastText(t *testing.T) {
	cases := []struct {
		name   string
		locale string
		snap   api.Snapshot
		want   string
	}{
		{
			name:   "zh-Hans active device matched in list",
			locale: api.LocaleZhHans,
			snap: api.Snapshot{
				ActiveDeviceID:   "AA:BB",
				ActiveDeviceName: "旧名称",
				Devices: []api.DeviceView{
					{ID: "AA:BB", Name: "卧室的 HomePod", Host: "192.168.1.10"},
				},
			},
			want: "已连接 卧室的 HomePod",
		},
		{
			name:   "zh-Hant manual device falls back to host",
			locale: api.LocaleZhHant,
			snap: api.Snapshot{
				ActiveDeviceID: "manual:1",
				Devices: []api.DeviceView{
					{ID: "manual:1", Name: "   ", Host: "192.168.1.20"},
				},
			},
			want: "已連線 192.168.1.20",
		},
		{
			name:   "ja falls back to ActiveDeviceName when missing from list",
			locale: api.LocaleJa,
			snap: api.Snapshot{
				ActiveDeviceID:   "CC:DD",
				ActiveDeviceName: "リビング HomePod",
			},
			want: "リビング HomePod に接続しました",
		},
		{
			name:   "ko falls back to HomePod when empty",
			locale: api.LocaleKo,
			snap:   api.Snapshot{},
			want:   "HomePod에 연결됨",
		},
		{
			name:   "en active device",
			locale: api.LocaleEn,
			snap: api.Snapshot{
				ActiveDeviceID:   "EE:FF",
				ActiveDeviceName: "Living Room",
			},
			want: "Connected to Living Room",
		},
	}
	for _, tc := range cases {
		if got := connectedToastTextForLocale(tc.snap, tc.locale); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestDaemonLocaleOverrideAndPersistence(t *testing.T) {
	t.Setenv("LUMAPOD_LOCALE", "ja-JP")
	path := t.TempDir() + "/locale"
	configureLocaleStorage(path)
	defer func() {
		configureLocaleStorage("")
		setDaemonLocale("")
	}()

	if got := effectiveLocale(); got != api.LocaleJa {
		t.Fatalf("expected detected ja, got %q", got)
	}
	if got := setDaemonLocale("zh-TW"); got != api.LocaleZhHant {
		t.Fatalf("expected override zh-Hant, got %q", got)
	}
	// Reload from disk.
	daemonLocaleState.mu.Lock()
	daemonLocaleState.override = ""
	daemonLocaleState.mu.Unlock()
	configureLocaleStorage(path)
	if got := effectiveLocale(); got != api.LocaleZhHant {
		t.Fatalf("expected persisted zh-Hant, got %q", got)
	}
	// Clear override returns to detected system locale.
	if got := setDaemonLocale(""); got != api.LocaleJa {
		t.Fatalf("expected system fallback ja, got %q", got)
	}
}

func TestEncodeToastRequest(t *testing.T) {
	if got := encodeToastRequest("   "); got != nil {
		t.Fatalf("expected nil for blank toast, got %v", got)
	}
	msg := "已连接 卧室的 HomePod"
	req := encodeToastRequest(msg)
	if len(req) != 3+len(msg) || req[0] != showToast {
		t.Fatalf("unexpected header: %v", req)
	}
	if n := int(binary.BigEndian.Uint16(req[1:3])); n != len(msg) {
		t.Fatalf("length=%d, want %d", n, len(msg))
	}
	if string(req[3:]) != msg {
		t.Fatalf("payload=%q, want %q", string(req[3:]), msg)
	}

	longMsg := strings.Repeat("音", 300)
	longReq := encodeToastRequest(longMsg)
	payload := string(longReq[3:])
	if len(payload) > maxToastBytes || !utf8.ValidString(payload) {
		t.Fatalf("invalid truncated UTF-8 payload: len=%d valid=%v", len(payload), utf8.ValidString(payload))
	}
}

func TestWakefulnessIsInteractive(t *testing.T) {
	for _, tc := range []struct {
		dump string
		want bool
	}{
		{"  mWakefulness=Awake\n  mWakefulnessChanging=false\n", true},
		{"  mWakefulness=Dreaming\n", true},
		{"  mWakefulness=Asleep\n", false},
		{"  mWakefulness=Dozing\n", false},
		{"", false},
	} {
		if got := wakefulnessIsInteractive(tc.dump); got != tc.want {
			t.Errorf("wakefulnessIsInteractive(%q) = %v, want %v", tc.dump, got, tc.want)
		}
	}
}

func TestDisconnectAndWaitIdleController(t *testing.T) {
	c, err := api.NewController(api.Options{DataDir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if disconnectAndWait(c, 200*time.Millisecond, 0) {
		t.Fatal("expected false for already-idle controller")
	}
}

func TestStutterToastTextAndTvFeatureDetection(t *testing.T) {
	for _, tc := range []struct {
		locale string
		ms     int
		want   string
	}{
		{api.LocaleZhHans, 200, "200 ms"},
		{api.LocaleZhHant, 500, "500 ms"},
		{api.LocaleJa, 1500, "1.5 s"},
		{api.LocaleKo, 1000, "1 s"},
		{api.LocaleEn, 200, "200 ms"},
	} {
		got := stutterToastTextForLocale(tc.ms, tc.locale)
		if !strings.Contains(got, tc.want) {
			t.Errorf("locale %s (%d ms): %q missing %q", tc.locale, tc.ms, got, tc.want)
		}
	}

	if !isTvFeaturesDump("feature:android.software.leanback\nfeature:android.hardware.wifi\n", "") {
		t.Fatal("leanback feature should detect TV")
	}
	if !isTvFeaturesDump("feature:android.hardware.wifi\n", "") {
		t.Fatal("non-touchscreen device should detect TV")
	}
	if isTvFeaturesDump("feature:android.hardware.touchscreen\nfeature:android.hardware.wifi\n", "default") {
		t.Fatal("touchscreen phone should not detect TV")
	}
	if !isTvFeaturesDump("", "nosdcard,tv") {
		t.Fatal("ro.build.characteristics=tv should detect TV")
	}
}
