// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package media

import (
	"path/filepath"
	"strings"
	"time"

	"lumapod/core/engine/capture"
)

const (
	netease   = "网易云音乐"
	qqMusic   = "QQ 音乐"
	kugou     = "酷狗音乐"
	kuwo      = "酷我音乐"
	soda      = "汽水音乐"
	lx        = "洛雪音乐"
	musicFree = "MusicFree"
	yesPlay   = "YesPlayMusic"
	salt      = "Salt Player"
)

var players = map[string]string{
	"cloudmusic.exe": netease, "qqmusic.exe": qqMusic,
	"kugou.exe": kugou, "kwmusic.exe": kuwo, "kwservice.exe": kuwo,
	"sodamusic.exe": soda, "lx-music-desktop.exe": lx,
	"musicfree.exe": musicFree, "yesplaymusic.exe": yesPlay,
	"saltplayer.exe": salt, "salt player.exe": salt,
}

func musicApp(id string) string {
	name := strings.ToLower(filepath.Base(strings.TrimSpace(id)))
	name = strings.TrimSuffix(name, ".exe")
	switch name {
	case "com.soda.music":
		return soda
	case "lx music":
		return lx
	}
	name = strings.ReplaceAll(name, " ", "")
	// Packaged Windows apps may include both a publisher and an app ID.
	for _, part := range strings.FieldsFunc(name, func(r rune) bool {
		return strings.ContainsRune(".!_", r)
	}) {
		if app := players[part+".exe"]; app != "" {
			return app
		}
		switch part {
		case "neteasecloudmusic", netease:
			return netease
		case "qq音乐":
			return qqMusic
		case "kugoumusic", kugou:
			return kugou
		case "kuwo", "kuwomusic", kuwo:
			return kuwo
		case soda:
			return soda
		case "lx-music", "lxmusic", lx:
			return lx
		case "椒盐音乐":
			return salt
		}
	}
	return ""
}

// Keep the Windows-selected player if it is playing. Only fall back to
// captions of known audio sessions, never to arbitrary foreground windows.
func playerTrack(tr *Track) *Track {
	if tr != nil && tr.Playing {
		if musicApp(tr.SourceApp) == "" || (tr.Title != "" && tr.Artist != "") {
			return tr
		}
		if title, artist, ok := splitCaption(tr.SourceApp, tr.Title); ok && tr.Artist == "" {
			tr.Title, tr.Artist = title, artist
			return tr
		}
	}
	active := capture.ActiveAudioWindows(players)
	if tr != nil && tr.Playing {
		return selectCaption(tr, tr.SourceApp, active[tr.SourceApp])
	}
	if len(active) == 1 {
		for app, titles := range active {
			if next := selectCaption(nil, app, titles); next != nil {
				if tr != nil && tr.SourceApp == app && normalized(tr.Title) == normalized(next.Title) &&
					normalized(tr.Artist) == normalized(next.Artist) {
					return tr // a paused player can keep its render session open
				}
				return next
			}
		}
	}
	return tr
}

func selectCaption(tr *Track, app string, titles []string) *Track {
	for _, caption := range titles {
		title, artist, ok := splitCaption(app, caption)
		if !ok || (tr != nil && tr.Title != "" && normalized(tr.Title) != normalized(title)) ||
			(tr != nil && tr.Artist != "" && normalized(tr.Artist) != normalized(artist)) {
			continue
		}
		if tr == nil {
			tr = &Track{SourceApp: app, Playing: true}
		}
		tr.Title, tr.Artist = title, artist
		return tr
	}
	if app == netease && (tr == nil || tr.Title == "") {
		// Some versions hide the main window caption. Only accept a recent
		// history entry while we have independent evidence of playback.
		if s, ok := recentNetease(); ok && s.current(time.Now()) {
			if tr == nil {
				tr = &Track{SourceApp: app, Playing: true}
			}
			if tr.Artist == "" || normalized(tr.Artist) == normalized(artistNames(s.Artists)) {
				tr.Title, tr.Artist, tr.Album = s.Name, artistNames(s.Artists), s.Album.Name
			}
		}
	}
	return tr
}

func splitCaption(app, caption string) (string, string, bool) {
	if strings.Contains(caption, "桌面歌词") || strings.Contains(caption, "MediaPlayer") {
		return "", "", false
	}
	if app == lx && strings.Contains(caption, "LX Music") {
		return "", "", false
	}
	if app == kugou || app == kuwo {
		// A scrolling title can wrap mid-song or even mid-app-name.
		if i := strings.Index(caption+caption, app+" "); i >= 0 && i < len(caption) {
			caption = strings.TrimSuffix((caption + caption)[i:i+len(caption)], " - ")
		}
	}
	for _, label := range []string{app, strings.ReplaceAll(app, " ", "")} {
		caption = strings.TrimPrefix(caption, label+" - ")
		caption = strings.TrimPrefix(caption, label+" ")
		caption = strings.TrimSuffix(caption, " - "+label)
	}
	title, artist, ok := strings.Cut(caption, " - ")
	if !ok && app == kuwo {
		title, artist, ok = strings.Cut(caption, "-")
	}
	if app == kugou {
		title, artist = artist, title
	}
	title, artist = strings.TrimSpace(title), strings.TrimSpace(artist)
	return title, artist, ok && title != "" && artist != ""
}
