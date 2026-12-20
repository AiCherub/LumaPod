// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package tray

import (
	"fmt"
	"image"
	"math"
	"os/exec"
	"strings"

	"lumapod/core/api"
	"lumapod/windows/autostart"
	"lumapod/windows/dialogs"
	"lumapod/windows/i18n"
)

type menuRowKind uint8

const (
	rowHeading menuRowKind = iota
	rowDetail
	rowSeparator
	rowAction
	rowSubmenu
	rowVolumeSlider
)

type liveDetailKind uint8

const (
	liveDetailNone liveDetailKind = iota
	liveDetailAlbum
	liveDetailScreen
)

type menuRow struct {
	kind                menuRowKind
	text, icon          string
	checked, disabled   bool
	swatch              []string
	liveDetail          liveDetailKind
	action              func()
	sub                 func() menuRows
	subWidth            int
	onVolume            func(float64)
	onMute              func() int
	sliderPct           int
	y0, y1              int
	muteRect, trackRect image.Rectangle
}

type menuRows []menuRow

func (rows *menuRows) add(r menuRow) { *rows = append(*rows, r) }
func (rows *menuRows) item(icon, text string, action func()) {
	rows.add(menuRow{kind: rowAction, icon: icon, text: text, action: action})
}
func (rows *menuRows) submenu(icon, text string, width int, sub func() menuRows) {
	rows.add(menuRow{kind: rowSubmenu, icon: icon, text: text, subWidth: width, sub: sub})
}
func (rows *menuRows) detail(text string) { rows.add(menuRow{kind: rowDetail, text: text}) }
func (rows *menuRows) separator()         { rows.add(menuRow{kind: rowSeparator}) }

func (a *App) menuRows(s api.Snapshot, launchEnabled bool) menuRows {
	cat := i18n.T()
	var rows menuRows
	rows.add(menuRow{kind: rowHeading, icon: "\uE7F5", text: statusLine(s), checked: s.Connected})
	if s.Connected {
		if dev, ok := activeDevice(s); ok {
			if meta := deviceSubtitle(dev); meta != "" {
				rows.detail(meta)
			}
		}
		switch {
		case s.LocalMuted:
			rows.detail(cat.DetailLocalMuted)
		case s.LocalMuteError != "":
			rows.detail(fmt.Sprintf(cat.DetailLocalMuteErrFmt, s.LocalMuteError))
		case !s.MuteLocalOnConnect:
			rows.detail(cat.DetailLocalSyncPlay)
		}
		set := a.volHooks.SetVolume
		if set == nil {
			set = a.ctrl.SetVolume
		}
		rows.add(menuRow{kind: rowVolumeSlider, sliderPct: clampPct(int(math.Round(s.ActiveVolume))), onVolume: set, onMute: a.volHooks.ToggleMute})
	}
	if s.CaptureError != "" {
		rows.detail(fmt.Sprintf(cat.DetailCaptureErrFmt, s.CaptureError))
	} else if s.Error != "" {
		rows.detail(fmt.Sprintf(cat.DetailHintErrFmt, s.Error))
	}
	if !s.Connected && !s.Busy && len(s.Devices) == 0 {
		rows.detail(cat.DetailNoDevices)
	}
	rows.separator()
	var manuals []api.DeviceView
	for _, d := range s.Devices {
		if d.Manual {
			manuals = append(manuals, d)
		}
		if d.Connected && s.Connected {
			continue
		} // already in the heading
		name := d.Name
		if !s.Busy {
			name = fmt.Sprintf(cat.MenuConnectFmt, name)
		} else if d.Connecting {
			name = fmt.Sprintf(cat.MenuConnectingFmt, name)
		}
		rows.add(menuRow{kind: rowAction, icon: "\uE703", text: name, checked: d.Connecting, disabled: !d.Online || s.Busy, action: func() {
			if err := a.ctrl.Connect(d.ID); err != nil {
				go dialogs.ShowError(0, i18n.T().ErrConnectTitle, err.Error())
			}
		}})
		if meta := deviceSubtitle(d); meta != "" {
			rows.detail(meta)
		}
	}
	if p := s.Pairing; p != nil {
		label := cat.MenuEnterPIN
		if p.Kind == "password" {
			label = cat.MenuEnterPassword
		}
		rows.item("\uE72E", label, func() { go a.promptPairingAsync(*p) })
	}
	if s.Busy || s.Connected {
		label := cat.MenuCancelConnect
		if s.Connected {
			label = cat.MenuDisconnectRestore
		}
		rows.item("\uE711", label, func() { a.ctrl.Disconnect() })
	}
	rows.item("\uE72C", cat.MenuRescan, func() { a.ctrl.Refresh() })
	rows.item("\uE710", cat.MenuAddManual, func() { go a.openAddDeviceDialog() })
	if len(manuals) > 0 {
		rows.submenu("\uE772", cat.MenuManageManual, 304, func() menuRows {
			var sub menuRows
			for _, d := range manuals {
				label := fmt.Sprintf(cat.MenuRemoveManualFmt, d.Name, d.Host, d.Port)
				sub.item("\uE74D", label, func() { _ = a.ctrl.RemoveManualDevice(d.ID) })
			}
			return sub
		})
	}

	rows.separator()
	rows.add(menuRow{kind: rowAction, icon: "\uE90B", text: cat.MenuLightAlbum, checked: s.LightMode == api.LightModeAlbum,
		action: func() { _ = a.ctrl.SetLightMode(api.LightModeAlbum) }})
	if s.LightMode == api.LightModeAlbum {
		rows.add(albumDetailRow(s))
	}
	rows.add(menuRow{kind: rowAction, icon: "\uE7F4", text: cat.MenuLightScreen, checked: s.LightMode == api.LightModeScreen,
		action: func() { _ = a.ctrl.SetLightMode(api.LightModeScreen) }})
	if s.LightMode == api.LightModeScreen {
		rows.add(screenDetailRow(s))
	}

	preset := menuRow{kind: rowSubmenu, icon: "\uE706", text: cat.MenuLightPreset, subWidth: 180, checked: s.LightMode == api.LightModePreset}
	if p, ok := i18n.FindPresetByID(s.PresetID); ok && preset.checked {
		preset.text += " · " + p.Name
		preset.swatch = p.Colors[:]
	}
	preset.sub = func() menuRows {
		var sub menuRows
		for _, p := range i18n.Presets() {
			sub.add(menuRow{kind: rowAction, text: p.Name, checked: s.LightMode == api.LightModePreset && s.PresetID == p.ID,
				swatch: p.Colors[:], action: func() { _ = a.ctrl.SelectPreset(p.ID) }})
		}
		return sub
	}
	rows.add(preset)
	custom := menuRow{kind: rowSubmenu, icon: "\uE790", text: cat.MenuLightCustomColor, subWidth: 212, checked: s.LightMode == api.LightModeCustomColor}
	if custom.checked {
		custom.swatch = s.Colors[:]
	}
	custom.sub = func() menuRows {
		var sub menuRows
		for i, hex := range s.Colors {
			sub.add(menuRow{kind: rowAction, text: fmt.Sprintf(cat.MenuColorSlotFmt, i+1, hex), swatch: []string{hex},
				action: func() { go a.openColorPicker(i, hex) }})
		}
		return sub
	}
	rows.add(custom)
	rows.item("\uE91B", cat.MenuImportImage, func() { go a.openImageImporter() })
	if s.HasCustomImage {
		label := cat.MenuUseImportedImage
		if s.CustomImageName != "" {
			label = fmt.Sprintf(cat.MenuImportedImageFmt, s.CustomImageName)
		}
		rows.add(menuRow{kind: rowAction, icon: "\uE7AA", text: label, checked: s.LightMode == api.LightModeCustomImage,
			swatch: s.CustomImageColors[:], action: func() { _ = a.ctrl.SetLightMode(api.LightModeCustomImage) }})
	}
	rows.add(menuRow{kind: rowAction, icon: "\uE708", text: cat.MenuLightOff, checked: s.LightMode == api.LightModeOff,
		action: func() { _ = a.ctrl.SetLightMode(api.LightModeOff) }})

	rows.separator()
	rows.submenu("\uE713", cat.MenuAudioSettings, 280, func() menuRows { return a.audioRows(s) })
	rows.add(menuRow{kind: rowAction, icon: "\uE768", text: cat.MenuAutostart, checked: launchEnabled, action: func() {
		if err := autostart.SetEnabled(!launchEnabled); err != nil {
			go dialogs.ShowError(0, i18n.T().ErrAutostartTitle, err.Error())
		}
	}})
	rows.add(menuRow{kind: rowAction, icon: "\uE71B", text: cat.MenuAutoConnectLast, checked: s.AutoConnectLast,
		action: func() { _ = a.ctrl.SetAutoConnectLast(!s.AutoConnectLast) }})
	rows.item("\uE946", cat.MenuAbout, func() { go a.openAboutDialog() })
	rows.separator()
	rows.item("\uE7E8", cat.MenuQuit, func() { procPostQuitMessage.Call(0) })
	return rows
}

func (a *App) audioRows(s api.Snapshot) menuRows {
	cat := i18n.T()
	var rows menuRows
	rows.add(menuRow{kind: rowAction, icon: "\uE74F", text: cat.MenuMuteLocalOnConnect, checked: s.MuteLocalOnConnect,
		action: func() { _ = a.ctrl.SetMuteLocalOnConnect(!s.MuteLocalOnConnect) }})
	rows.add(menuRow{kind: rowAction, icon: "\uEA8F", text: cat.MenuStutterNotify, checked: s.StutterNotify,
		action: func() { _ = a.ctrl.SetStutterNotify(!s.StutterNotify) }})
	if a.ctrl != nil {
		if eps, err := a.ctrl.CaptureEndpoints(); err == nil && len(eps) > 0 {
			rows.submenu("\uE7F5", cat.MenuCaptureDevice, 308, func() menuRows {
				var sub menuRows
				sub.add(menuRow{kind: rowAction, text: cat.MenuFollowSystemDefaultOutput, checked: s.CaptureEndpointID == "",
					action: func() { a.ctrl.SetCaptureEndpoint("", "") }})
				sub.separator()
				for _, ep := range eps {
					sub.add(menuRow{kind: rowAction, text: ep.Name, checked: ep.Selected, action: func() { a.ctrl.SetCaptureEndpoint(ep.ID, ep.Name) }})
				}
				return sub
			})
		}
	}
	latencyText := cat.MenuLatency + " · " + formatLatencyMS(s.LatencyMS)
	rows.submenu("\uE916", latencyText, 232, func() menuRows { return a.latencyRows(s) })
	rows.separator()
	rows.submenu("\uE774", cat.MenuLanguage, 180, func() menuRows { return a.languageRows() })
	rows.separator()
	rows.item("\uE767", cat.MenuOpenSoundSettings, func() {
		_ = exec.Command("cmd", "/c", "start", "", "ms-settings:sound").Start()
	})
	rows.item("\uE946", cat.MenuSoundGlowGuide, func() {
		c := i18n.T()
		go dialogs.ShowInfo(0, c.SoundGlowGuideTitle, c.SoundGlowGuideBody)
	})
	rows.item("\uE8B7", cat.MenuOpenConfigDir, func() { _ = exec.Command("explorer.exe", a.ctrl.DataDir()).Start() })
	return rows
}

func (a *App) latencyRows(s api.Snapshot) menuRows {
	cat := i18n.T()
	mode := s.LatencyMode
	if mode == "" {
		mode = api.LatencyLow
	}
	customMS := s.LatencyCustomMS
	if customMS < api.LatencyMinMS || customMS > api.LatencyMaxMS {
		customMS = api.DefaultLatencyCustomMS
	}
	setPreset := func(m string) func() {
		return func() {
			if a.ctrl == nil {
				return
			}
			if err := a.ctrl.SetLatency(m, 0); err != nil {
				go dialogs.ShowError(0, i18n.T().ErrSetLatencyTitle, err.Error())
			}
		}
	}
	var rows menuRows
	rows.add(menuRow{kind: rowAction, text: cat.LatencyLow, checked: mode == api.LatencyLow, action: setPreset(api.LatencyLow)})
	rows.add(menuRow{kind: rowAction, text: cat.LatencyBalanced, checked: mode == api.LatencyBalanced, action: setPreset(api.LatencyBalanced)})
	rows.add(menuRow{kind: rowAction, text: cat.LatencyStandard, checked: mode == api.LatencyStandard, action: setPreset(api.LatencyStandard)})
	rows.add(menuRow{kind: rowAction, text: cat.LatencyStable, checked: mode == api.LatencyStable, action: setPreset(api.LatencyStable)})
	rows.separator()
	rows.add(menuRow{
		kind:    rowAction,
		text:    fmt.Sprintf(cat.LatencyCustomFmt, formatLatencyMS(customMS)),
		checked: mode == api.LatencyCustom,
		action:  func() { go a.openCustomLatencyDialog(customMS) },
	})
	return rows
}

func formatLatencyMS(ms int) string {
	if ms <= 0 {
		ms = api.LatencyLowMS
	}
	switch {
	case ms >= 1000 && ms%1000 == 0:
		return fmt.Sprintf("%d s", ms/1000)
	case ms > 1000:
		return fmt.Sprintf("%.1f s", float64(ms)/1000.0)
	default:
		return fmt.Sprintf("%d ms", ms)
	}
}

func (a *App) languageRows() menuRows {
	cat := i18n.T()
	pref := i18n.Preference()
	var rows menuRows
	rows.add(menuRow{kind: rowAction, text: cat.MenuLanguageSystem, checked: pref == i18n.PrefSystem,
		action: func() { a.setLanguage(i18n.PrefSystem) }})
	rows.separator()
	for _, lang := range i18n.SupportedLanguages {
		tag := lang.Tag
		rows.add(menuRow{kind: rowAction, text: lang.NativeLabel, checked: pref == tag,
			action: func() { a.setLanguage(tag) }})
	}
	return rows
}

func albumDetailRow(s api.Snapshot) menuRow {
	cat := i18n.T()
	info := menuRow{
		kind:       rowDetail,
		text:       cat.AlbumDetailWaiting,
		swatch:     append([]string(nil), s.Colors[:]...),
		liveDetail: liveDetailAlbum,
	}
	if tr := s.Track; tr != nil && tr.HasArtwork {
		artist := tr.Artist
		if artist == "" {
			artist = tr.Source
		}
		info.text = tr.Title
		if artist != "" {
			if info.text != "" {
				info.text += " · "
			}
			info.text += artist
		}
		if info.text == "" {
			info.text = cat.AlbumDetailUsingCover
		}
		info.swatch = append([]string(nil), tr.Colors[:]...)
	} else if s.ScreenColors != nil {
		info.text = cat.AlbumDetailFallbackScreen
		info.swatch = append([]string(nil), s.ScreenColors[:]...)
	} else if !s.Connected {
		info.text = cat.AlbumDetailFallbackOnConnect
	}
	return info
}

func screenDetailRow(s api.Snapshot) menuRow {
	cat := i18n.T()
	info := menuRow{
		kind:       rowDetail,
		text:       cat.ScreenDetailOnConnect,
		swatch:     append([]string(nil), s.Colors[:]...),
		liveDetail: liveDetailScreen,
	}
	if s.ScreenColors != nil {
		info.text = cat.ScreenDetailActive
		info.swatch = append([]string(nil), s.ScreenColors[:]...)
	} else if s.Connected {
		info.text = cat.ScreenDetailWaiting
	}
	return info
}

func activeDevice(s api.Snapshot) (api.DeviceView, bool) {
	for _, d := range s.Devices {
		if d.Connected || (s.ActiveDeviceID != "" && d.ID == s.ActiveDeviceID) {
			return d, true
		}
	}
	return api.DeviceView{}, false
}

func deviceSubtitle(d api.DeviceView) string {
	var parts []string
	if model := strings.TrimSpace(d.Model); model != "" {
		if d.Stereo {
			model += i18n.T().DeviceStereoSuffix
		}
		parts = append(parts, model)
	}
	if host := strings.TrimSpace(d.Host); host != "" {
		if d.Port != 0 && d.Port != 7000 {
			host = fmt.Sprintf("%s:%d", host, d.Port)
		}
		parts = append(parts, host)
	}
	if fw := strings.TrimSpace(d.Firmware); fw != "" {
		if !strings.HasPrefix(fw, "v") && !strings.HasPrefix(fw, "V") {
			fw = "v" + fw
		}
		parts = append(parts, fw)
	}
	return strings.Join(parts, " · ")
}
