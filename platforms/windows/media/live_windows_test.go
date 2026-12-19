// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package media

import (
	"context"
	"os"
	"testing"
	"time"

	"lumapod/core/engine/lamp"
)

// These opt-in checks never use personal listening history for network queries.
func TestCatalogLive(t *testing.T) {
	if os.Getenv("LUMAPOD_TEST_CATALOG") != "1" {
		t.Skip("set LUMAPOD_TEST_CATALOG=1 for public catalog tests")
	}
	t.Setenv("LOCALAPPDATA", t.TempDir())
	for _, app := range []string{netease, qqMusic, kugou, kuwo} {
		t.Run(app, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
			defer cancel()
			album := "乐与怒"
			if app == netease {
				album = "海阔天空"
			}
			key := songKey{app, "海阔天空", "Beyond", album, ""}
			raw := searchCover(ctx, app, key)
			if raw == "" {
				t.Fatal("no matching song")
			}
			data := downloadCover(ctx, raw)
			if _, _, err := lamp.NormalizeImage(data); err != nil {
				t.Fatalf("invalid image (%d bytes) at %s: %v", len(data), raw, err)
			}
			t.Logf("decoded %d bytes", len(data))
			if id := map[string]string{netease: "347230", qqMusic: "4835784"}[app]; id != "" {
				key.id = id
				if !validCover(downloadCover(ctx, coverByID(ctx, key))) {
					t.Fatal("could not resolve service ID")
				}
			}
		})
	}
}

func TestNeteaseLocalLive(t *testing.T) {
	if os.Getenv("LUMAPOD_TEST_NETEASE_LOCAL") != "1" {
		t.Skip("set LUMAPOD_TEST_NETEASE_LOCAL=1 to verify a local NetEase library")
	}
	s, ok := recentNetease()
	if !ok || s.Playtime == 0 || s.Duration <= 0 || s.Name == "" || len(s.Artists) == 0 || s.Album.PicURL == "" {
		t.Fatal("expected a playable history entry with artwork")
	}
	if neteaseCover(songKey{netease, s.Name, artistNames(s.Artists), s.Album.Name, ""}) != s.Album.PicURL {
		t.Fatal("latest album not matched")
	}
}
