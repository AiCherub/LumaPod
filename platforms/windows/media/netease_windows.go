// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package media

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

type neteaseSong struct {
	Name               string
	Artists            []artist
	Album              struct{ Name, PicURL string }
	Playtime, Duration int64 // milliseconds
}

func (s neteaseSong) current(now time.Time) bool {
	age := now.UnixMilli() - s.Playtime
	return age >= 0 && age < min(s.Duration, 30*60*1000)
}

func (s neteaseSong) candidate() candidate {
	return candidate{s.Name, artistNames(s.Artists), s.Album.Name, s.Album.PicURL}
}

func neteasePath(parts ...string) string {
	root := os.Getenv("LOCALAPPDATA")
	if root == "" {
		return ""
	}
	return filepath.Join(root, "NetEase", "CloudMusic", filepath.Join(parts...))
}

func neteaseCover(key songKey) string {
	if recent, ok := recentNetease(); ok {
		if c := recent.candidate(); c.matches(key) {
			return c.cover
		}
	}
	// The queue also works when the current history row hasn't been
	// committed yet or the database is busy.
	f, err := os.Open(neteasePath("webdata", "file", "playingList"))
	if err != nil {
		return ""
	}
	defer f.Close()
	var queue struct {
		List []struct{ Track neteaseSong }
	}
	if json.NewDecoder(io.LimitReader(f, 12<<20)).Decode(&queue) != nil {
		return ""
	}
	var cover string
	for _, item := range queue.List {
		if c := item.Track.candidate(); c.matches(key) {
			if cover != "" && cover != c.cover {
				return "" // multiple releases in the queue
			}
			cover = c.cover
		}
	}
	return cover
}

// WinSQLite is part of Windows 10/11. Read one row, without changing the
// player's journal mode, installing a driver, or keeping a connection open.
var (
	sqlite      = windows.NewLazySystemDLL("winsqlite3.dll")
	sqlOpen     = sqlite.NewProc("sqlite3_open_v2")
	sqlClose    = sqlite.NewProc("sqlite3_close")
	sqlPrepare  = sqlite.NewProc("sqlite3_prepare_v2")
	sqlStep     = sqlite.NewProc("sqlite3_step")
	sqlText     = sqlite.NewProc("sqlite3_column_text")
	sqlBytes    = sqlite.NewProc("sqlite3_column_bytes")
	sqlFinalize = sqlite.NewProc("sqlite3_finalize")
)

func recentNetease() (neteaseSong, bool) {
	var song neteaseSong
	path := neteasePath("Library", "webdb.dat")
	if path == "" || sqlOpen.Find() != nil {
		return song, false
	}
	const readOnly, row = 1, 100
	filename, _ := syscall.BytePtrFromString(path)
	var db, stmt uintptr
	rc, _, _ := sqlOpen.Call(uintptr(unsafe.Pointer(filename)), uintptr(unsafe.Pointer(&db)), readOnly, 0)
	if db != 0 {
		defer sqlClose.Call(db)
	}
	if rc != 0 || db == 0 {
		return song, false
	}
	query, _ := syscall.BytePtrFromString("SELECT jsonStr FROM historyTracks ORDER BY playtime DESC LIMIT 1")
	rc, _, _ = sqlPrepare.Call(db, uintptr(unsafe.Pointer(query)), ^uintptr(0), uintptr(unsafe.Pointer(&stmt)), 0)
	if rc != 0 || stmt == 0 {
		return song, false
	}
	defer sqlFinalize.Call(stmt)
	if rc, _, _ = sqlStep.Call(stmt); rc != row {
		return song, false
	}
	ptr, _, _ := sqlText.Call(stmt, 0)
	n, _, _ := sqlBytes.Call(stmt, 0)
	if ptr == 0 || n == 0 || n > 256<<10 {
		return song, false
	}
	if json.Unmarshal(unsafe.Slice((*byte)(nativePtr(ptr)), n), &song) != nil || song.Name == "" {
		return song, false
	}
	return song, true
}
