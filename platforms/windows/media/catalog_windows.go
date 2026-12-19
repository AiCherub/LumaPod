// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package media

import (
	"bytes"
	"context"
	"encoding/json"
	"html"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type songKey struct {
	app, title, artist, album, id string
}

func serviceID(app, genre string) string {
	prefix, id, ok := strings.Cut(genre, "-")
	if !ok || len(id) == 0 || len(id) > 20 {
		return ""
	}
	if app == qqMusic && prefix == "QQ" {
		for _, r := range id {
			if !(r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z') {
				return ""
			}
		}
		return id
	}
	if app == netease && prefix == "NCM" {
		if n, err := strconv.ParseUint(id, 10, 64); err == nil && n > 0 {
			return id
		}
	}
	return ""
}

type candidate struct {
	title, artist, album, cover string
}

type artist struct{ Name string }

func artistNames(artists []artist) string {
	names := make([]string, 0, len(artists))
	for _, a := range artists {
		names = append(names, a.Name)
	}
	return strings.Join(names, "/")
}

func normalized(s string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case unicode.IsSpace(r), unicode.Is(unicode.Cf, r):
			return -1
		case r >= '！' && r <= '～':
			r -= '！' - '!'
		}
		return unicode.ToLower(r)
	}, html.UnescapeString(s))
}

var artistSeparators = strings.NewReplacer("、", "/", "&", "/", ",", "/", ";", "/")

func (c candidate) matches(key songKey) bool {
	// Keep version labels such as Live and remix. Never guess from title alone.
	return c.cover != "" && key.title != "" && (key.artist != "" || key.id != "") &&
		normalized(c.title) == normalized(key.title) &&
		(key.artist == "" || artistSeparators.Replace(normalized(c.artist)) == artistSeparators.Replace(normalized(key.artist))) &&
		(key.album == "" || normalized(c.album) == normalized(key.album))
}

var coverClient = &http.Client{
	Timeout:       4 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func fetch(ctx context.Context, address, referrer string, limit int64) []byte {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil
	}
	req.Header.Set("Referer", referrer)
	resp, err := coverClient.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK || resp.ContentLength > limit {
		return nil
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || int64(len(data)) > limit {
		return nil
	}
	return data
}

func qqCover(mid string) string {
	return "https://y.gtimg.cn/music/photo_new/T002R500x500M000" + url.PathEscape(mid) + ".jpg"
}

func coverByID(ctx context.Context, key songKey) string {
	switch key.app {
	case netease:
		var r struct{ Songs []neteaseSong }
		data := fetch(ctx, "https://music.163.com/api/song/detail/?ids=%5B"+key.id+"%5D", "https://music.163.com/", 256<<10)
		if json.Unmarshal(data, &r) == nil && len(r.Songs) == 1 {
			if c := r.Songs[0].candidate(); c.matches(key) {
				return c.cover
			}
		}
	case qqMusic:
		var r struct {
			Data []struct {
				Name   string
				Singer []artist
				Album  struct{ Name, Mid string }
			}
		}
		field := "songid="
		if _, err := strconv.ParseUint(key.id, 10, 64); err != nil {
			field = "songmid="
		}
		data := fetch(ctx, "https://c.y.qq.com/v8/fcg-bin/fcg_play_single_song.fcg?format=json&"+field+key.id, "https://y.qq.com/", 256<<10)
		if json.Unmarshal(data, &r) == nil && len(r.Data) == 1 {
			s := r.Data[0]
			if (candidate{s.Name, artistNames(s.Singer), s.Album.Name, s.Album.Mid}).matches(key) {
				return qqCover(s.Album.Mid)
			}
		}
	}
	return ""
}

// Search the player's own catalog when available. Other supported music
// clients use the same title/artist/album checks against shared catalogs.
func searchCover(ctx context.Context, source string, key songKey) string {
	q := url.QueryEscape(key.title + " " + key.artist)
	const limit = 1 << 20
	switch source {
	case netease:
		var r struct {
			Result struct {
				Songs []struct {
					Name string
					Ar   []artist
					Al   struct{ Name, PicURL string }
				}
			}
		}
		data := fetch(ctx, "https://music.163.com/api/cloudsearch/pc?type=1&limit=10&offset=0&s="+q, "https://music.163.com/", limit)
		if json.Unmarshal(data, &r) == nil {
			for _, s := range r.Result.Songs {
				c := candidate{s.Name, artistNames(s.Ar), s.Al.Name, s.Al.PicURL}
				if c.matches(key) {
					return c.cover
				}
			}
		}
	case qqMusic:
		var r struct {
			Data struct {
				Song struct {
					List []struct {
						SongName, AlbumName, AlbumMid string
						Singer                        []artist
					}
				}
			}
		}
		data := fetch(ctx, "https://c.y.qq.com/soso/fcgi-bin/client_search_cp?format=json&p=1&n=10&w="+q, "https://y.qq.com/", limit)
		if json.Unmarshal(data, &r) == nil {
			for _, s := range r.Data.Song.List {
				c := candidate{s.SongName, artistNames(s.Singer), s.AlbumName, s.AlbumMid}
				if c.matches(key) {
					return qqCover(s.AlbumMid)
				}
			}
		}
	case kugou:
		var r struct {
			Data struct {
				Lists []struct {
					SongName, SingerName, AlbumName string
					Images                          struct {
						Cover string `json:"union_cover"`
					} `json:"trans_param"`
				}
			}
		}
		data := fetch(ctx, "https://songsearch.kugou.com/song_search_v2?platform=WebFilter&iscorrection=1&privilege_filter=0&page=1&pagesize=8&keyword="+q, "https://www.kugou.com/", limit)
		if json.Unmarshal(data, &r) == nil {
			for _, s := range r.Data.Lists {
				c := candidate{s.SongName, s.SingerName, s.AlbumName, s.Images.Cover}
				if c.matches(key) {
					return strings.ReplaceAll(c.cover, "{size}", "480")
				}
			}
		}
	case kuwo:
		var r struct {
			AbsList []struct {
				Name, Artist, Album string
				Pic                 string `json:"web_albumpic_short"`
			}
		}
		data := fetch(ctx, "https://www.kuwo.cn/search/searchMusicBykeyWord?vipver=1&client=kt&ft=music&cluster=0&strategy=2012&encoding=utf8&rformat=json&mobi=1&issubtitle=1&show_copyright_off=1&pn=0&rn=10&all="+q, "https://www.kuwo.cn/", limit)
		if json.Unmarshal(data, &r) == nil {
			for _, s := range r.AbsList {
				c := candidate{s.Name, s.Artist, s.Album, s.Pic}
				if _, path, ok := strings.Cut(s.Pic, "/"); ok && c.matches(key) {
					return "https://img2.kuwo.cn/star/albumcover/500/" + path
				}
			}
		}
	}
	return ""
}

// Neither a player cache nor a search result may direct requests outside
// the music providers' image hosts. Upgrade legacy HTTP URLs before use.
func downloadCover(ctx context.Context, raw string) []byte {
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return nil
	}
	u.Scheme = "https"
	var referrer string
	switch strings.ToLower(u.Host) {
	case "p1.music.126.net", "p2.music.126.net", "p3.music.126.net", "p4.music.126.net":
		u.RawQuery = "param=600y600"
		referrer = "https://music.163.com/"
	case "y.gtimg.cn":
		referrer = "https://y.qq.com/"
	case "imge.kugou.com", "imgessl.kugou.com":
		referrer = "https://www.kugou.com/"
	case "img2.kuwo.cn":
		referrer = "https://www.kuwo.cn/"
	default:
		return nil
	}
	data := fetch(ctx, u.String(), referrer, maxArtworkBytes)
	if !validCover(data) {
		return nil
	}
	return data
}

func validCover(data []byte) bool {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || min(cfg.Width, cfg.Height) < 32 || max(cfg.Width, cfg.Height) > 4096 {
		return false
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return false
	}
	// Some sessions supply a full-sized, completely transparent PNG.
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y += max(1, b.Dy()/24) {
		for x := b.Min.X; x < b.Max.X; x += max(1, b.Dx()/24) {
			if _, _, _, a := img.At(x, y).RGBA(); a != 0 {
				return true
			}
		}
	}
	return false
}

func lookupCover(ctx context.Context, key songKey) []byte {
	if key.id != "" {
		if data := downloadCover(ctx, coverByID(ctx, key)); data != nil {
			return data
		}
		key.id = ""
	}
	if key.artist == "" {
		return nil
	}
	var sources []string
	switch key.app {
	case netease:
		if data := downloadCover(ctx, neteaseCover(key)); data != nil {
			return data
		}
		sources = []string{netease}
	case qqMusic, kugou, kuwo:
		sources = []string{key.app}
	case soda, lx, musicFree, yesPlay, salt:
		sources = []string{netease, qqMusic}
	}
	for _, source := range sources {
		if data := downloadCover(ctx, searchCover(ctx, source, key)); data != nil {
			return data
		}
	}
	return nil
}
