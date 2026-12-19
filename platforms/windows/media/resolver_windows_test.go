// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package media

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMusicApps(t *testing.T) {
	for id, want := range map[string]string{
		"C:\\Music\\cloudmusic.exe":   netease,
		"Tencent.QQMusic_123!App":     qqMusic,
		"KuGou.exe":                   kugou,
		"KwMusic.exe":                 kuwo,
		"com.soda.music":              soda,
		"com.toside.lx-music-desktop": lx,
		"MusicFree.exe":               musicFree,
		"YesPlayMusic.exe":            yesPlay,
		"Salt Player.exe":             salt,
	} {
		if got := friendlyAppName(id); got != want || musicApp(got) != want {
			t.Errorf("%s => %q, want %q", id, got, want)
		}
	}
	for _, id := range []string{"chrome.exe", "msedge.exe", "Spotify", "othercloudmusic.exe", "OtherSodaMusic", "foo", "QQ.exe"} {
		if musicApp(friendlyAppName(id)) != "" {
			t.Errorf("unexpected provider for %q", id)
		}
	}
}

func TestPlayerCaptions(t *testing.T) {
	for _, tc := range []struct{ app, caption, title, artist string }{
		{netease, "晴天 - 周杰伦", "晴天", "周杰伦"},
		{qqMusic, "稻香 - 周杰伦 - QQ音乐", "稻香", "周杰伦"},
		{kuwo, "酷我音乐 夏天-歌手 ", "夏天", "歌手"},
		{kugou, "还是他 - 酷狗音乐 陶喆 - 爱我", "爱我还是他", "陶喆"},
		{kugou, "酷狗音乐 G-Dragon - Run - ", "Run", "G-Dragon"},
		{musicFree, "Song - A&B", "Song", "A&B"},
		{lx, "歌名 - 甲、乙", "歌名", "甲、乙"},
		{soda, "歌名 - 作者 - 汽水音乐", "歌名", "作者"},
		{salt, "Title - Artist", "Title", "Artist"},
		{yesPlay, "City - A/B", "City", "A/B"},
	} {
		title, artist, ok := splitCaption(tc.app, tc.caption)
		if !ok || title != tc.title || artist != tc.artist {
			t.Errorf("%q => %q / %q", tc.caption, title, artist)
		}
	}
	for _, caption := range []string{"网易云音乐", "桌面歌词 - QQ音乐", "MediaPlayer - 123", " - 甲", "QQ音乐 - 设置"} {
		if _, _, ok := splitCaption(qqMusic, caption); ok {
			t.Errorf("accepted %q", caption)
		}
	}
	tr := &Track{SourceApp: qqMusic, Playing: true, Title: "当前"}
	got := selectCaption(tr, qqMusic, []string{"上一首 - 甲", "当前 - 乙"})
	if got.Artist != "乙" || got.Title != "当前" {
		t.Fatalf("stale title replaced current song: %+v", got)
	}
}

func TestSongIdentity(t *testing.T) {
	key := songKey{qqMusic, "夜（Live）", "A / 乙", "演唱会", ""}
	c := candidate{"夜 (live)", "a、乙", "演唱会", "url"}
	if !c.matches(key) {
		t.Fatal("equivalent punctuation or artist separator rejected")
	}
	for _, wrong := range []candidate{
		{"夜", c.artist, c.album, "url"}, {c.title, "乙", c.album, "url"}, {c.title, c.artist, "其他专辑", "url"},
	} {
		if wrong.matches(key) {
			t.Errorf("mismatched recording accepted %+v", wrong)
		}
	}
	key.artist = ""
	if c.matches(key) {
		t.Fatal("title alone matched")
	}
	for _, tc := range []struct{ app, genre, id string }{
		{netease, "NCM-347230", "347230"}, {qqMusic, "QQ-001yS0N33yPm1B", "001yS0N33yPm1B"},
		{qqMusic, "QQ-123", "123"}, {qqMusic, "QQ-x&y", ""}, {netease, "QQ-123", ""}, {netease, "NCM-1&", ""},
	} {
		if got := serviceID(tc.app, tc.genre); got != tc.id {
			t.Errorf("genre %q => %q", tc.genre, got)
		}
	}
}

func TestLocalNeteaseQueue(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	path := neteasePath("webdata", "file", "playingList")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	const queue = `{"list":[{"track":{"name":"同名歌","artists":[{"name":"甲"}],"album":{"name":"A","picUrl":"1"}}},{"track":{"name":"同名歌","artists":[{"name":"乙"}],"album":{"name":"B","picUrl":"2"}}},{"track":{"name":"同名歌","artists":[{"name":"乙"}],"album":{"name":"C","picUrl":"3"}}}]}`
	if err := os.WriteFile(path, []byte(queue), 0600); err != nil {
		t.Fatal(err)
	}
	key := songKey{netease, "同名歌", "乙", "B", ""}
	if cover := neteaseCover(key); cover != "2" {
		t.Fatalf("wrong release %q", cover)
	}
	key.album = ""
	if cover := neteaseCover(key); cover != "" {
		t.Fatalf("ambiguous album guessed: %q", cover)
	}
	now := time.Now()
	s := neteaseSong{Playtime: now.Add(-time.Minute).UnixMilli(), Duration: 120000}
	if !s.current(now) || s.current(now.Add(time.Hour)) || s.current(now.Add(-time.Hour)) {
		t.Fatal("bad playback time check")
	}
}

func testPNG(t *testing.T, side int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, side, side))
	for i := range img.Pix {
		img.Pix[i] = 255
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCatalogResponses(t *testing.T) {
	t.Setenv("LOCALAPPDATA", t.TempDir())
	art := testPNG(t, 80)
	old := coverClient.Transport
	defer func() { coverClient.Transport = old }()
	fixtures := map[string]string{
		"music.163.com":        `{"result":{"songs":[{"name":"Song","ar":[{"name":"B"}],"al":{"name":"LP","picUrl":"bad"}},{"name":"Song","ar":[{"name":"A"}],"al":{"name":"LP","picUrl":"http://p3.music.126.net/a.jpg"}}]}}`,
		"c.y.qq.com":           `{"data":{"song":{"list":[{"songname":"Song","singer":[{"name":"A"}],"albumname":"LP","albummid":"abc"}]}}}`,
		"songsearch.kugou.com": `{"data":{"lists":[{"SongName":"Song","SingerName":"A","AlbumName":"LP","trans_param":{"union_cover":"http://imge.kugou.com/stdmusic/{size}/a.jpg"}}]}}`,
		"www.kuwo.cn":          `{"abslist":[{"NAME":"Song","ARTIST":"A","ALBUM":"LP","web_albumpic_short":"120/abc.jpg"}]}`,
	}
	coverClient.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.Scheme != "https" {
			t.Fatal("insecure request")
		}
		body, ok := fixtures[req.URL.Host]
		if !ok {
			switch req.URL.String() {
			case "https://p3.music.126.net/a.jpg?param=600y600", "https://y.gtimg.cn/music/photo_new/T002R500x500M000abc.jpg", "https://imge.kugou.com/stdmusic/480/a.jpg", "https://img2.kuwo.cn/star/albumcover/500/abc.jpg":
				body = string(art)
			default:
				t.Fatalf("unexpected outbound request %q", req.URL)
			}
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	for _, app := range []string{netease, qqMusic, kuwo, kugou, lx, salt, soda, musicFree, yesPlay} {
		if got := lookupCover(t.Context(), songKey{app, "Song", "A", "LP", ""}); !bytes.Equal(got, art) {
			t.Errorf("%s: missing artwork", app)
		}
	}
	for _, bad := range []string{"http://127.0.0.1/test", "file:///abc", "https://p3.music.126.net.example.com/x", "https://x@p3.music.126.net/x", "https://y.gtimg.cn:123/logo"} {
		if downloadCover(t.Context(), bad) != nil {
			t.Fatal("unexpected host accepted")
		}
	}
	var transparent bytes.Buffer
	if err := png.Encode(&transparent, image.NewRGBA(image.Rect(0, 0, 256, 256))); err != nil {
		t.Fatal(err)
	}
	if validCover(art[:len(art)/2]) || validCover(testPNG(t, 1)) || validCover(transparent.Bytes()) {
		t.Fatal("invalid thumbnail accepted")
	}
}

func TestResolverSwitchAndRetry(t *testing.T) {
	art := testPNG(t, 100)
	r := coverResolver{lookup: func(ctx context.Context, key songKey) []byte {
		if key.title == "old" {
			<-ctx.Done()
		}
		return art
	}}
	defer r.reset()
	track := Track{SourceApp: qqMusic, Playing: true, Title: "old", Artist: "A"}
	r.apply(&track)
	pending := r.pending
	if pending == nil {
		t.Fatal("no request")
	}
	r.apply(&track)
	if r.pending != pending {
		t.Fatal("duplicate request")
	}
	track.Title = "new"
	r.apply(&track)
	if r.pending == pending {
		t.Fatal("channel reused across tracks")
	}
	select {
	case <-pending:
	case <-time.After(time.Second):
		t.Fatal("previous lookup not canceled")
	}
	r.finish(<-r.pending)
	r.apply(&track)
	if !bytes.Equal(track.Artwork, art) || track.ArtworkMIME != "image/png" {
		t.Fatal("missing replacement")
	}
	track.Artwork = nil
	r.apply(&track)
	if r.pending != nil || len(track.Artwork) == 0 {
		t.Fatal("lookup not cached")
	}
	track.Artwork = nil
	track.Title = "unavailable"
	r.apply(&track)
	r.finish(nil)
	r.apply(&track)
	if r.pending != nil || track.Artwork != nil {
		t.Fatal("failed lookup retried too soon or stale art present")
	}
	r.apply(nil)
	if r.key != (songKey{}) {
		t.Fatal("session not released")
	}
}

func TestResolverSMTCPriority(t *testing.T) {
	r := coverResolver{lookup: func(context.Context, songKey) []byte { return nil }}
	defer r.reset()
	browser := Track{Title: "video", Artist: "channel", SourceApp: "Edge", Playing: true, Artwork: testPNG(t, 1)}
	r.apply(&browser)
	if len(browser.Artwork) != 0 || r.pending != nil {
		t.Fatal("browser placeholder should trigger only the local screen fallback")
	}
	for _, tr := range []*Track{
		{Title: "Song", Artist: "A", SourceApp: "Chrome", Playing: true},
		{Title: "Song", Artist: "A", SourceApp: kuwo, Playing: false},
		{Title: "Song", SourceApp: netease, Playing: true},
	} {
		r.apply(tr)
		if r.pending != nil {
			t.Fatal("lookup outside allowed sources")
		}
	}
	art := testPNG(t, 128)
	tr := Track{Title: "A", Artist: "artist", Album: "LP", SourceApp: kugou, Playing: true, Artwork: art}
	r.apply(&tr)
	tr.Title = "B"
	r.apply(&tr)
	if r.pending != nil || !bytes.Equal(tr.Artwork, art) {
		t.Fatal("valid shared cover replaced")
	}
	tr.Title, tr.Album = "C", "other album"
	r.apply(&tr)
	if r.pending == nil || len(tr.Artwork) > 0 {
		t.Fatal("stale cover retained")
	}
	tr.Artwork = testPNG(t, 129)
	r.apply(&tr)
	if r.pending != nil || len(tr.Artwork) == 0 {
		t.Fatal("fresh SMTC thumbnail not restored")
	}
}
