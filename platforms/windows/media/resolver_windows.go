// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package media

import (
	"context"
	"crypto/sha256"
	"net/http"
	"strings"
	"time"
)

// The polling thread owns all state. Each lookup gets a new, buffered reply
// channel, so a slow response cannot overwrite a later song's artwork.
type coverResolver struct {
	lookup  func(context.Context, songKey) []byte
	key     songKey
	hash    [32]byte
	usable  bool
	cover   []byte
	pending chan []byte
	cancel  context.CancelFunc
	retry   time.Time
}

func (r *coverResolver) reset() {
	if r.cancel != nil {
		r.cancel()
	}
	*r = coverResolver{lookup: r.lookup}
}

func (r *coverResolver) finish(data []byte) {
	r.cancel()
	r.cancel, r.pending = nil, nil
	r.cover = data
	if len(data) == 0 {
		r.retry = time.Now().Add(time.Minute)
	}
}

func (r *coverResolver) apply(tr *Track) {
	if tr == nil {
		r.reset()
		return
	}
	supported := musicApp(tr.SourceApp) != ""
	key := songKey{tr.SourceApp, tr.Title, tr.Artist, tr.Album, tr.serviceID}
	hash := sha256.Sum256(tr.Artwork)
	changed := key != r.key
	if changed || hash != r.hash {
		// Some clients publish their logo or the previous thumbnail across
		// unrelated albums. Don't reject a shared cover within one album.
		stale := supported && key.app == r.key.app && hash == r.hash &&
			(key.title != r.key.title || key.artist != r.key.artist) &&
			(key.album != r.key.album || key.album == "")
		if changed {
			r.reset()
		}
		r.key, r.hash = key, hash
		r.usable = !stale && validCover(tr.Artwork)
		if r.usable {
			if r.cancel != nil {
				r.cancel()
				r.cancel, r.pending = nil, nil
			}
			return
		}
	}
	if r.usable {
		return
	}
	tr.Artwork, tr.ArtworkMIME = r.cover, ""
	if len(r.cover) > 0 {
		tr.ArtworkMIME = http.DetectContentType(r.cover)
		return
	}
	if !supported || !tr.Playing || r.pending != nil || time.Now().Before(r.retry) ||
		normalized(key.title) == "" || (key.id == "" && normalized(key.artist) == "") ||
		len(key.title)+len(key.artist) > 768 || strings.ContainsAny(key.title+key.artist, "\r\n\\") {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	reply := make(chan []byte, 1)
	r.pending, r.cancel = reply, cancel
	lookup := r.lookup
	go func() { reply <- lookup(ctx, key) }()
}
