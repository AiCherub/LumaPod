// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package tray

import (
	"image"
	"runtime"
	"slices"
	"testing"
	"time"

	"lumapod/core/api"
	"lumapod/windows/i18n"
	"lumapod/windows/internal/fluent"
)

func connectedMenu(scale float64, hooks VolumeHooks) *fluentMenu {
	snap := api.Snapshot{
		Connected: true, Busy: true, ActiveDeviceName: "客厅 HomePod", ActiveVolume: 62, LocalMuted: true,
		LightMode: api.LightModePreset, PresetID: "aurora", Colors: api.Presets()[0].Colors,
		Devices: []api.DeviceView{{Name: "客厅 HomePod", Connected: true, Online: true}},
	}
	m := &fluentMenu{rows: New(nil, hooks).menuRows(snap, false), scale: scale, work: image.Rect(-2560, 0, 0, 1400)}
	m.layout(274)
	return m
}

func TestMenuVolumeControls(t *testing.T) {
	var sent []int
	m := connectedMenu(1.25, VolumeHooks{SetVolume: func(p float64) { sent = append(sent, int(p)) }})
	m.moveSelection(1)
	i := m.hoverIdx
	if i < 0 || m.rows[i].kind != rowVolumeSlider {
		t.Fatal("first keyboard target must be the slider")
	}
	r := &m.rows[i]
	tr := r.trackRect
	for x, want := range map[int]int{tr.Min.X - 30: 0, (tr.Min.X + tr.Max.X) / 2: 50, tr.Max.X + 30: 100} {
		if got := sliderPctFromX(r, x); got != want {
			t.Fatalf("x=%d: got %d, want %d", x, got, want)
		}
	}
	// Touchpad wheel fragments must accumulate, not each produce a full step.
	m.wheel(tr.Min, 60)
	m.wheel(tr.Min, 60)
	m.keyDown(0x25)
	m.keyDown(0x27)
	m.keyDown(0x20)
	m.keyDown(0x20)
	if !slices.Equal(sent, []int{64, 62, 64, 0, 64}) {
		t.Fatalf("volume sequence %v", sent)
	}
	m.draggingIdx = i
	m.lastVolSent = time.Now()
	m.setVolume(r, 92, false)
	m.syncVolume(70)
	if r.sliderPct != 92 {
		t.Fatal("receiver echo moved the thumb while dragging")
	}
	m.draggingIdx = -1
	m.setVolume(r, 92, true)
	m.setVolume(r, 92, true)
	if !slices.Equal(sent[5:], []int{92}) {
		t.Fatalf("drag final value sent %v", sent[5:])
	}
	m.syncVolume(25)
	if r.sliderPct != 25 {
		t.Fatal("receiver update after dragging ignored")
	}
}

func TestMenuMuteAndLayout(t *testing.T) {
	for _, scale := range []float64{1, 1.25, 1.5, 2} {
		count := 0
		m := connectedMenu(scale, VolumeHooks{ToggleMute: func() int { count++; return 0 }})
		sliders := 0
		for i, r := range m.rows {
			if r.kind != rowVolumeSlider {
				continue
			}
			sliders++
			if r.trackRect.Inset(-m.px(10)).Overlaps(r.muteRect) {
				t.Fatalf("overlapping targets at %.2f", scale)
			}
			p := r.muteRect.Min.Add(r.muteRect.Size().Div(2))
			m.mouseButton(p, true)
			m.mouseButton(p, false)
			if count != 1 || m.rows[i].sliderPct != 0 {
				t.Fatal("mute hook was not used")
			}
		}
		if sliders != 1 {
			t.Fatalf("got %d sliders", sliders)
		}
		m.pos = m.anchor(image.Pt(-10, 1420))
		if !image.Rect(0, 0, m.width, m.height).Add(m.pos).In(m.work) {
			t.Fatal("menu outside secondary monitor")
		}
	}
	for _, r := range New(nil, VolumeHooks{}).menuRows(api.Snapshot{}, false) {
		if r.kind == rowVolumeSlider {
			t.Fatal("no slider without an active receiver")
		}
	}
}

func TestSubmenuPlacementAndScrolling(t *testing.T) {
	for _, tc := range []struct {
		x, width int
		left     bool
	}{{12, 447, false}, {300, 585, true}} {
		m := connectedMenu(1, VolumeHooks{})
		m.work = image.Rect(0, 0, tc.width, 330)
		m.layout(274)
		m.pos = image.Pt(tc.x, 6)
		sub := &fluentMenu{work: m.work, scale: 1, parent: m}
		for _, r := range m.rows {
			if r.sub != nil {
				sub.rows = r.sub()
				sub.layout(r.subWidth)
				break
			}
		}
		if len(sub.rows) != len(api.Presets()) {
			t.Fatal("missing preset submenu")
		}
		sub.pos = m.submenuPosition(sub, 220)
		if tc.left && sub.pos.X+sub.width > m.pos.X || !tc.left && sub.pos.X < m.pos.X+m.width {
			t.Fatalf("submenu covers parent, root %v, sub %v", m.pos, sub.pos)
		}
		if sub.maxScroll == 0 {
			t.Fatal("expected scrollable preset list")
		}
		sub.moveSelection(-1)
		last := len(sub.rows) - 1
		if sub.hoverIdx != last || sub.hitRow(sub.rows[last].y0-sub.scroll) != last {
			t.Fatal("last row out of reach")
		}
		sub.wheel(sub.pos.Add(image.Pt(30, 30)), 120)
		if sub.scroll >= sub.maxScroll {
			t.Fatal("wheel did not scroll")
		}
	}
}

func TestMenuRendering(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	for _, scale := range []float64{1, 1.25, 1.5, 2} {
		for _, light := range []bool{false, true} {
			m := connectedMenu(scale, VolumeHooks{})
			m.theme = fluent.Palette(light)
			pad := m.px(14)
			m.frame = fluent.NewCanvas(m.width+2*pad, m.height+2*pad, scale)
			if m.frame == nil {
				t.Fatal("could not allocate menu bitmap")
			}
			m.frame.Rect = m.frame.Rect.Sub(image.Pt(pad, pad))
			m.render()
			if a := m.frame.RGBAAt(3, m.height/2).A; a == 0 || a == 255 {
				t.Fatal("lost panel translucency")
			}
			if m.frame.RGBAAt(0, 0).A >= 128 {
				t.Fatal("square panel corner")
			}
			m.moveSelection(1)
			m.moveSelection(1)
			row := m.rows[m.hoverIdx]
			before := m.frame.RGBAAt(m.width-m.px(12), row.y0+m.px(8))
			m.render()
			if m.frame.RGBAAt(m.width-m.px(12), row.y0+m.px(8)) == before {
				t.Fatal("missing hover feedback")
			}
			drawSwatch(m.frame, image.Rect(15, 8, 48, 20), []string{"#FF0000", "#00FF00", "#0000FF"})
			if m.frame.RGBAAt(20, 14).R != 255 || m.frame.RGBAAt(30, 14).G != 255 || m.frame.RGBAAt(42, 14).B != 255 {
				t.Fatal("incorrect swatch colors")
			}
			m.frame.Close()
		}
	}
}

func TestScreenColorMenuPlacementAndSwatchSync(t *testing.T) {
	origPref := i18n.Preference()
	t.Cleanup(func() { i18n.SetPreference(origPref) })
	i18n.SetPreference(api.LocaleZhHans)

	base := api.Presets()[0].Colors
	screen := [3]string{"#112233", "#445566", "#778899"}
	snap := api.Snapshot{
		Connected: true,
		LightMode: api.LightModeScreen,
		Colors:    base,
	}
	rows := New(nil, VolumeHooks{}).menuRows(snap, false)
	albumIdx, screenIdx, presetIdx := -1, -1, -1
	for i, r := range rows {
		switch r.text {
		case "随系统专辑封面":
			albumIdx = i
		case "屏幕画面取色":
			screenIdx = i
		case "预设灯效":
			presetIdx = i
		}
	}
	if albumIdx < 0 || screenIdx != albumIdx+1 || presetIdx <= screenIdx {
		t.Fatalf("unexpected light mode order: album=%d screen=%d preset=%d", albumIdx, screenIdx, presetIdx)
	}
	if !rows[screenIdx].checked {
		t.Fatal("screen color row should be checked in LightModeScreen")
	}
	detailIdx := screenIdx + 1
	if detailIdx >= len(rows) || rows[detailIdx].kind != rowDetail {
		t.Fatal("expected detail row under screen color item")
	}
	if !slices.Equal(rows[detailIdx].swatch, base[:]) {
		t.Fatalf("initial screen detail swatch = %v, want %v", rows[detailIdx].swatch, base)
	}

	m := &fluentMenu{rows: rows, scale: 1, work: image.Rect(0, 0, 1920, 1080)}
	snap.ScreenColors = &screen
	m.syncDetail(snap)
	if !slices.Equal(m.rows[detailIdx].swatch, screen[:]) || m.rows[detailIdx].text != "每 5 秒从屏幕取色" {
		t.Fatalf("synced screen detail = (%q, %v), want (每 5 秒从屏幕取色, %v)", m.rows[detailIdx].text, m.rows[detailIdx].swatch, screen)
	}
}

func TestDisconnectedMenuPreviewUpdatesForAlbumAndScreen(t *testing.T) {
	origPref := i18n.Preference()
	t.Cleanup(func() { i18n.SetPreference(origPref) })
	i18n.SetPreference(api.LocaleZhHans)

	base := api.Presets()[0].Colors
	forest := [3]string{"#224422", "#336633", "#112211"}
	sunset := [3]string{"#CC5522", "#FFAA44", "#882244"}
	album := [3]string{"#FF5500", "#FFAA00", "#0088FF"}

	currentSample := forest
	app := New(nil, VolumeHooks{})
	app.sampleScreen = func() [3]string { return currentSample }

	// Disconnected screen mode must preview current desktop colors instead of preset colors.
	screenSnap := app.withDisconnectedPreview(api.Snapshot{
		Connected: false,
		LightMode: api.LightModeScreen,
		Colors:    base,
	}, true)
	if screenSnap.ScreenColors == nil || *screenSnap.ScreenColors != forest {
		t.Fatalf("disconnected screen preview = %v, want %v", screenSnap.ScreenColors, forest)
	}
	rows := app.menuRows(screenSnap, false)
	var screenDetail menuRow
	for _, r := range rows {
		if r.liveDetail == liveDetailScreen {
			screenDetail = r
		}
	}
	if screenDetail.text != "每 5 秒从屏幕取色" || !slices.Equal(screenDetail.swatch, forest[:]) {
		t.Fatalf("disconnected screen detail = (%q, %v), want (每 5 秒从屏幕取色, %v)", screenDetail.text, screenDetail.swatch, forest)
	}

	// Open-menu live sync updates the preview swatch while staying disconnected.
	m := &fluentMenu{rows: rows, scale: 1, work: image.Rect(0, 0, 1920, 1080)}
	currentSample = sunset
	updated := app.withDisconnectedPreview(api.Snapshot{
		Connected: false,
		LightMode: api.LightModeScreen,
		Colors:    base,
	}, true)
	m.syncDetail(updated)
	for _, r := range m.rows {
		if r.liveDetail == liveDetailScreen {
			if !slices.Equal(r.swatch, sunset[:]) {
				t.Fatalf("live synced disconnected screen swatch = %v, want %v", r.swatch, sunset)
			}
		}
	}

	// Disconnected album mode without artwork previews screen colors, then switches to artwork live.
	albumNoArt := app.withDisconnectedPreview(api.Snapshot{
		Connected: false,
		LightMode: api.LightModeAlbum,
		Colors:    base,
	}, true)
	albumRows := app.menuRows(albumNoArt, false)
	mAlbum := &fluentMenu{rows: albumRows, scale: 1, work: image.Rect(0, 0, 1920, 1080)}
	for _, r := range mAlbum.rows {
		if r.liveDetail == liveDetailAlbum {
			if r.text != "暂无专辑封面，使用屏幕画面取色" || !slices.Equal(r.swatch, sunset[:]) {
				t.Fatalf("disconnected album fallback = (%q, %v), want (暂无专辑封面，使用屏幕画面取色, %v)", r.text, r.swatch, sunset)
			}
		}
	}
	albumWithArt := app.withDisconnectedPreview(api.Snapshot{
		Connected: false,
		LightMode: api.LightModeAlbum,
		Colors:    base,
		Track:     &api.TrackInfo{Title: "夜曲", Artist: "周杰伦", HasArtwork: true, Colors: album},
	}, true)
	if albumWithArt.ScreenColors != nil {
		t.Fatal("album mode with artwork should not sample screen")
	}
	mAlbum.syncDetail(albumWithArt)
	for _, r := range mAlbum.rows {
		if r.liveDetail == liveDetailAlbum {
			if r.text != "夜曲 · 周杰伦" || !slices.Equal(r.swatch, album[:]) {
				t.Fatalf("disconnected album artwork detail = (%q, %v), want (夜曲 · 周杰伦, %v)", r.text, r.swatch, album)
			}
		}
	}
}

func TestHomePodDeviceSubtitlesInMenu(t *testing.T) {
	origPref := i18n.Preference()
	t.Cleanup(func() { i18n.SetPreference(origPref) })
	i18n.SetPreference(api.LocaleZhHans)

	app := New(nil, VolumeHooks{})
	snap := api.Snapshot{
		Connected:        true,
		ActiveDeviceID:   "hp-1",
		ActiveDeviceName: "卧室的 HomePod",
		ActiveVolume:     50,
		LocalMuted:       true,
		Devices: []api.DeviceView{
			{
				ID:        "hp-1",
				Name:      "卧室的 HomePod",
				Model:     "HomePod mini 2",
				Host:      "192.168.1.50",
				Port:      7000,
				Firmware:  "27.3",
				Online:    true,
				Connected: true,
			},
			{
				ID:       "hp-2",
				Name:     "客厅 HomePod",
				Model:    "HomePod (2nd gen)",
				Host:     "192.168.1.51",
				Port:     7000,
				Firmware: "27.2",
				Stereo:   true,
				Online:   true,
			},
			{
				ID:     "manual-1",
				Name:   "书房音箱",
				Model:  "HomePod (手动)",
				Host:   "192.168.1.88",
				Port:   7001,
				Manual: true,
				Online: true,
			},
		},
	}

	rows := app.menuRows(snap, false)
	if len(rows) < 2 || rows[0].kind != rowHeading || rows[1].kind != rowDetail || rows[1].text != "HomePod mini 2 · 192.168.1.50 · v27.3" {
		t.Fatalf("connected device subtitle missing or wrong: rows[0..2]=%+v", rows[:min(3, len(rows))])
	}

	wantScanned := map[string]string{
		"连接 客厅 HomePod": "HomePod (2nd gen) 立体声对 · 192.168.1.51 · v27.2",
		"连接 书房音箱":       "HomePod (手动) · 192.168.1.88:7001",
	}
	for title, wantMeta := range wantScanned {
		found := false
		for i := range rows {
			if rows[i].kind == rowAction && rows[i].text == title {
				if i+1 >= len(rows) || rows[i+1].kind != rowDetail || rows[i+1].text != wantMeta {
					t.Fatalf("row %q subtitle = %+v, want %q", title, rows[i+1], wantMeta)
				}
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("missing device row %q", title)
		}
	}

	autoIdx, aboutIdx, quitIdx := -1, -1, -1
	for i, r := range rows {
		switch r.text {
		case "启动后自动连接上次设备":
			autoIdx = i
		case "关于此程序":
			aboutIdx = i
		case "退出 LumaPod":
			quitIdx = i
		}
	}
	if autoIdx < 0 || aboutIdx != autoIdx+1 || quitIdx <= aboutIdx {
		t.Fatalf("unexpected about row position: auto=%d about=%d quit=%d", autoIdx, aboutIdx, quitIdx)
	}
}

func TestMenuLocalizationAndLanguageSubmenu(t *testing.T) {
	origPref := i18n.Preference()
	t.Cleanup(func() { i18n.SetPreference(origPref) })

	ctrl, err := api.NewController(api.Options{DataDir: t.TempDir(), Locale: api.LocaleEn})
	if err != nil {
		t.Fatal(err)
	}
	app := New(ctrl, VolumeHooks{})

	cases := []struct {
		locale       string
		wantQuit     string
		wantAurora   string
		wantLangMenu string
	}{
		{api.LocaleZhHans, "退出 LumaPod", "极光", "语言"},
		{api.LocaleZhHant, "結束 LumaPod", "極光", "語言"},
		{api.LocaleJa, "LumaPod を終了", "オーロラ", "言語"},
		{api.LocaleKo, "LumaPod 종료", "오로라", "언어"},
		{api.LocaleEn, "Quit LumaPod", "Aurora", "Language"},
	}

	snap := api.Snapshot{
		Connected: true,
		LightMode: api.LightModePreset,
		PresetID:  "aurora",
		Colors:    api.Presets()[0].Colors,
	}

	for _, tc := range cases {
		app.setLanguage(tc.locale)
		if got := ctrl.Language(); got != tc.locale {
			t.Fatalf("locale %s: ctrl.Language() = %q", tc.locale, got)
		}
		if got := ctrl.Locale(); got != tc.locale {
			t.Fatalf("locale %s: ctrl.Locale() = %q", tc.locale, got)
		}

		rows := app.menuRows(snap, false)
		var foundQuit, foundPreset, foundLang bool
		for _, r := range rows {
			if r.text == tc.wantQuit {
				foundQuit = true
			}
			if r.kind == rowSubmenu && r.icon == "\uE706" && r.sub != nil {
				for _, p := range r.sub() {
					if p.text == tc.wantAurora {
						foundPreset = true
					}
				}
			}
			if r.kind == rowSubmenu && r.icon == "\uE713" && r.sub != nil {
				for _, subRow := range r.sub() {
					if subRow.icon == "\uE774" && subRow.text == tc.wantLangMenu && subRow.sub != nil {
						langItems := subRow.sub()
						if len(langItems) != 7 { // Follow System + separator + 5 languages
							t.Fatalf("locale %s: got %d language rows, want 7", tc.locale, len(langItems))
						}
						foundLang = true
					}
				}
			}
		}
		if !foundQuit || !foundPreset || !foundLang {
			t.Fatalf("locale %s: foundQuit=%v foundPreset=%v foundLang=%v", tc.locale, foundQuit, foundPreset, foundLang)
		}
	}
}

func TestLatencySubmenuAndStutterNotification(t *testing.T) {
	origPref := i18n.Preference()
	t.Cleanup(func() { i18n.SetPreference(origPref) })
	i18n.SetPreference(api.LocaleZhHans)

	ctrl, err := api.NewController(api.Options{DataDir: t.TempDir(), Locale: api.LocaleZhHans})
	if err != nil {
		t.Fatal(err)
	}
	app := New(ctrl, VolumeHooks{})

	snap := ctrl.Snapshot()
	rows := app.menuRows(snap, false)
	var latencyRow menuRow
	found := false
	var audioSub menuRows
	for _, r := range rows {
		if r.kind == rowSubmenu && r.icon == "\uE713" && r.sub != nil {
			audioSub = r.sub()
			for _, subRow := range audioSub {
				if subRow.kind == rowSubmenu && subRow.icon == "\uE916" {
					latencyRow = subRow
					found = true
					break
				}
			}
		}
	}
	if len(audioSub) < 2 || audioSub[0].text != "连接时静音本机扬声器" || audioSub[1].text != "检测到卡顿时弹出通知" || !audioSub[1].checked {
		t.Fatalf("unexpected top audio settings rows: %+v", audioSub[:min(2, len(audioSub))])
	}
	audioSub[1].action()
	if ctrl.Snapshot().StutterNotify {
		t.Fatal("clicking stutter notify toggle should disable StutterNotify")
	}
	if !found || latencyRow.sub == nil {
		t.Fatal("missing latency submenu under Audio & Settings")
	}
	if latencyRow.text != "连接延迟 · 200 ms" {
		t.Fatalf("latencyRow.text = %q, want 连接延迟 · 200 ms", latencyRow.text)
	}
	items := latencyRow.sub()
	if len(items) != 6 { // 4 presets + separator + custom
		t.Fatalf("got %d latency rows, want 6", len(items))
	}
	if !items[0].checked || items[1].checked {
		t.Fatalf("unexpected initial checkmarks: %+v", items)
	}
	// Clicking Balanced (500 ms) updates controller latency.
	items[1].action()
	if got := ctrl.Snapshot(); got.LatencyMode != api.LatencyBalanced || got.LatencyMS != api.LatencyBalancedMS {
		t.Fatalf("after clicking Balanced: mode=%q ms=%d", got.LatencyMode, got.LatencyMS)
	}

	// Stutter notification triggers once per StutterAlertSeq increment.
	var notices []string
	app.showBalloon = func(title, body string) {
		notices = append(notices, title+"|"+body)
	}
	app.handleStutterSnapshot(api.Snapshot{LatencyMS: 200, StutterAlertSeq: 0})
	app.handleStutterSnapshot(api.Snapshot{LatencyMS: 200, StutterAlertSeq: 1})
	app.handleStutterSnapshot(api.Snapshot{LatencyMS: 200, StutterAlertSeq: 1})
	app.handleStutterSnapshot(api.Snapshot{LatencyMS: 500, StutterAlertSeq: 2})
	if len(notices) != 2 {
		t.Fatalf("got %d notifications %v, want 2", len(notices), notices)
	}
}
