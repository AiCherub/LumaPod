// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package media

import "testing"

func TestSMTCReadOnce(t *testing.T) {
	tr, err := ReadOnce()
	if err != nil {
		t.Fatalf("SMTC ReadOnce failed: %v", err)
	}
	if tr == nil {
		t.Log("SMTC initialized cleanly (no active media session right now)")
		return
	}
	t.Logf("SMTC active track: title=%q artist=%q album=%q app=%q playing=%v artwork=%d bytes (%s)",
		tr.Title, tr.Artist, tr.Album, tr.SourceApp, tr.Playing, len(tr.Artwork), tr.ArtworkMIME)
}
