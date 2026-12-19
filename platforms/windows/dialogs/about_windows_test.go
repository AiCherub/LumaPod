// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package dialogs

import (
	"image"
	"net/url"
	"runtime"
	"testing"

	"lumapod/core/api"
	"lumapod/windows/i18n"
	"lumapod/windows/internal/fluent"
)

func TestAboutMetadataHelpers(t *testing.T) {
	origVer, origTime, origPref := AppVersion, BuildTime, i18n.Preference()
	t.Cleanup(func() {
		AppVersion, BuildTime = origVer, origTime
		i18n.SetPreference(origPref)
	})
	i18n.SetPreference(api.LocaleZhHans)

	AppVersion = "1.0.0"
	if got := aboutVersionBadge(); got != "v1.0.0-Windows" {
		t.Fatalf("aboutVersionBadge() = %q, want v1.0.0-Windows", got)
	}
	AppVersion = "v2.0.1"
	if got := aboutVersionBadge(); got != "v2.0.1-Windows" {
		t.Fatalf("aboutVersionBadge() = %q, want v2.0.1-Windows", got)
	}
	AppVersion = ""
	if got := aboutVersionBadge(); got != "v1.0.0-Windows" {
		t.Fatalf("empty aboutVersionBadge() = %q, want v1.0.0-Windows", got)
	}

	BuildTime = "2026-12-17 10:30:00 UTC+08:00"
	if got := aboutBuildTimeText(); got != "2026-12-17 10:30:00 UTC+08:00" {
		t.Fatalf("aboutBuildTimeText() = %q", got)
	}
	BuildTime = "   "
	wantDev := map[string]string{
		api.LocaleZhHans: "开发构建",
		api.LocaleZhHant: "開發建置",
		api.LocaleJa:     "開発ビルド",
		api.LocaleKo:     "개발 빌드",
		api.LocaleEn:     "Dev Build",
	}
	for loc, want := range wantDev {
		i18n.SetPreference(loc)
		if got := aboutBuildTimeText(); got != want {
			t.Fatalf("locale %s: blank aboutBuildTimeText() = %q, want %q", loc, got, want)
		}
	}
}

func TestAboutOpenSourceProjects(t *testing.T) {
	origPref := i18n.Preference()
	t.Cleanup(func() { i18n.SetPreference(origPref) })

	for _, loc := range []string{api.LocaleZhHans, api.LocaleZhHant, api.LocaleJa, api.LocaleKo, api.LocaleEn} {
		i18n.SetPreference(loc)
		seen := make(map[string]bool)
		for _, project := range openSourceProjects {
			u, err := url.Parse(project.url)
			if err != nil || u.Scheme != "https" || u.Host == "" || seen[project.url] {
				t.Fatalf("locale %s: invalid or duplicate project link %q", loc, project.url)
			}
			seen[project.url] = true
			credit := openSourceProjectCredit(project.name)
			if project.name == "" || credit.Author == "" || credit.Usage == "" {
				t.Fatalf("locale %s: incomplete project credit for %q: %+v", loc, project.name, credit)
			}
		}
	}

	for _, scale := range []float64{1, 1.25, 1.5, 2} {
		l := buildAboutLayout(scale)
		if l.projectsTitle.Min.Y < l.card2.Max.Y || l.projectsCard.Min.Y < l.projectsTitle.Max.Y {
			t.Fatalf("scale %.2f: open-source section overlaps metadata", scale)
		}
		// Simulate a short display. Every row must be reachable, including
		// the last link, and must still point to its own project after scrolling.
		l.height = l.px(450)
		maxScroll := l.contentHeight - l.height
		for i, r := range l.projectRects {
			l.scroll = min(r.Min.Y, maxScroll)
			visible := r.Sub(image.Pt(0, l.scroll))
			if !visible.In(image.Rect(0, 0, l.width, l.height)) {
				t.Fatalf("scale %.2f: project %d off screen at scroll %d", scale, i, l.scroll)
			}
			link := visible.Min.Add(image.Pt(l.px(30), l.px(60)))
			if hit := l.hitTest(link); hit != hoverProject+aboutHover(i) {
				t.Fatalf("scale %.2f: project %d hit target %d", scale, i, hit)
			}
		}
		if l.scroll != maxScroll || l.hitTest(image.Pt(l.width/2, l.height-1)) != hoverNone {
			t.Fatalf("scale %.2f: unexpected last scroll position or clickable bottom margin", scale)
		}
	}
}

func TestAboutScrollbar(t *testing.T) {
	for _, scale := range []float64{1, 1.25, 1.5, 2} {
		l := buildAboutLayout(scale)
		for _, height := range []int{l.height, l.px(450)} {
			l.height, l.scroll = height, 0
			bar := l.scrollbar()
			if bar.thumb.Empty() || bar.thumb.Min.Y != bar.track.Min.Y || bar.track.Min.X < l.projectsCard.Max.X {
				t.Fatalf("scale %.2f: invalid scrollbar geometry %+v", scale, bar)
			}
			if bar.scrollAt(-height) != 0 || bar.scrollAt(height) != l.contentHeight-height {
				t.Fatalf("scale %.2f: dragging outside the window did not clamp", scale)
			}
			for _, offset := range []int{bar.maxScroll / 2, bar.maxScroll} {
				l.scroll = offset
				b := l.scrollbar()
				if b.track != bar.track || !b.thumb.In(b.track) || b.thumb.Dy() != bar.thumb.Dy() {
					t.Fatalf("scale %.2f: scrolling moved the track or changed the thumb size", scale)
				}
				if l.hitTest(image.Pt(l.width-1, b.thumb.Min.Y)) != hoverScroll {
					t.Fatalf("scale %.2f: thumb no longer responds in the right margin", scale)
				}
				l.scroll = b.scrollAt(b.thumb.Min.Y)
				if l.scrollbar().thumb != b.thumb {
					t.Fatalf("scale %.2f: thumb jumped at drag start", scale)
				}
			}
			if l.scroll != bar.maxScroll || l.scrollbar().thumb.Max.Y != bar.track.Max.Y {
				t.Fatalf("scale %.2f: scrollbar cannot reach the bottom", scale)
			}
		}
		l.height, l.scroll = l.contentHeight, 0
		if !l.scrollbar().track.Empty() || l.hitTest(image.Pt(l.width-1, l.height/2)) != hoverNone {
			t.Fatalf("scale %.2f: scrollbar visible without overflow", scale)
		}
	}
}

func TestAboutDialogLayoutAndRender(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	for _, scale := range []float64{1, 1.25, 1.5, 2} {
		l := buildAboutLayout(scale)
		bounds := image.Rect(0, 0, l.width, l.height)
		if !l.card1.In(bounds) || !l.card2.In(bounds) {
			t.Fatalf("scale %.2f: cards outside bounds %v: card1=%v card2=%v", scale, bounds, l.card1, l.card2)
		}
		if l.card1.Overlaps(l.card2) {
			t.Fatalf("scale %.2f: cards overlap", scale)
		}
		needDescH := fluent.MeasureWrapHeight(l.descRect.Dx(), scale, i18n.T().AboutDescription, fluent.Font{Size: 13})
		if needDescH <= 0 || l.descRect.Dy() < needDescH || l.descRect.Max.Y >= l.card1.Max.Y-l.px(12) {
			t.Fatalf("scale %.2f: description clipped: descRect=%v needH=%d card1=%v", scale, l.descRect, needDescH, l.card1)
		}
		if l.linkRect.Overlaps(l.copyRect) || l.copyRect.Overlaps(l.openRect) || l.linkRect.Overlaps(l.openRect) {
			t.Fatalf("scale %.2f: interactive targets overlap: link=%v copy=%v open=%v", scale, l.linkRect, l.copyRect, l.openRect)
		}
		center := func(r image.Rectangle) image.Point { return r.Min.Add(r.Size().Div(2)) }
		if l.hitTest(center(l.linkRect)) != hoverLink ||
			l.hitTest(center(l.copyRect)) != hoverCopy ||
			l.hitTest(center(l.openRect)) != hoverOpen ||
			l.hitTest(image.Pt(2, 2)) != hoverNone {
			t.Fatalf("scale %.2f: unexpected hitTest results", scale)
		}

		for _, light := range []bool{false, true} {
			for _, acrylic := range []bool{false, true} {
				c := fluent.NewCanvas(l.width, l.height, scale)
				if c == nil {
					t.Fatalf("scale %.2f: failed to create canvas", scale)
				}
				theme := fluent.Palette(light)
				renderAbout(c, l, theme, acrylic, hoverCopy, hoverNone, false)
				bar := l.scrollbar()
				thumb := center(bar.thumb)
				if got := c.RGBAAt(thumb.X, thumb.Y); got.R != theme.Rail.R || got.G != theme.Rail.G || got.B != theme.Rail.B {
					t.Fatalf("scale %.2f: scrollbar does not match the theme: %+v", scale, got)
				}
				bgAlpha := c.RGBAAt(2, 2).A
				if acrylic && (bgAlpha == 0 || bgAlpha == 255) {
					t.Fatalf("scale %.2f light=%v: acrylic background lost translucency (alpha=%d)", scale, light, bgAlpha)
				}
				if !acrylic && bgAlpha != 255 {
					t.Fatalf("scale %.2f light=%v: fallback background not opaque (alpha=%d)", scale, light, bgAlpha)
				}
				iconCenter := c.RGBAAt(center(l.iconRect).X, center(l.iconRect).Y)
				if iconCenter.R != 0xF2 || iconCenter.G != 0x9A || iconCenter.B != 0xDC {
					t.Fatalf("scale %.2f light=%v acrylic=%v: center bar pixel = %+v, want #F29ADC", scale, light, acrylic, iconCenter)
				}
				// Re-rendering on the same canvas must not accumulate translucent alpha.
				scrolled := l
				scrolled.scroll = l.contentHeight - l.height
				renderAbout(c, scrolled, theme, acrylic, hoverProject+aboutHover(len(openSourceProjects)-1), hoverNone, false)
				if c.Bounds() != bounds {
					t.Fatalf("scale %.2f: scrolling changed the canvas origin", scale)
				}
				if c.RGBAAt(thumb.X, thumb.Y) != c.RGBAAt(2, 2) {
					t.Fatalf("scale %.2f: scrollbar left a track or stale pixels after scrolling", scale)
				}
				renderAbout(c, l, theme, acrylic, hoverCopy, hoverCopy, false)
				renderAbout(c, l, theme, acrylic, hoverLink, hoverNone, true)
				if c.RGBAAt(2, 2).A != bgAlpha {
					t.Fatalf("scale %.2f light=%v acrylic=%v: background alpha drifted %d -> %d", scale, light, acrylic, bgAlpha, c.RGBAAt(2, 2).A)
				}
				c.Close()
			}
		}
	}
}

func TestAboutLayoutAcrossAllFiveLocales(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	origPref := i18n.Preference()
	t.Cleanup(func() { i18n.SetPreference(origPref) })

	for _, loc := range []string{api.LocaleZhHans, api.LocaleZhHant, api.LocaleJa, api.LocaleKo, api.LocaleEn} {
		i18n.SetPreference(loc)
		l := buildAboutLayout(1.25)
		needDescH := fluent.MeasureWrapHeight(l.descRect.Dx(), 1.25, i18n.T().AboutDescription, fluent.Font{Size: 13})
		if needDescH <= 0 || l.descRect.Dy() < needDescH || l.descRect.Max.Y >= l.card1.Max.Y-l.px(12) {
			t.Fatalf("locale %s: description clipped: descRect=%v needH=%d card1=%v", loc, l.descRect, needDescH, l.card1)
		}
		if l.linkRect.Overlaps(l.copyRect) || l.copyRect.Overlaps(l.openRect) {
			t.Fatalf("locale %s: interactive targets overlap", loc)
		}
		c := fluent.NewCanvas(l.width, l.height, 1.25)
		if c == nil {
			t.Fatalf("locale %s: failed to create canvas", loc)
		}
		renderAbout(c, l, fluent.Palette(false), false, hoverCopy, hoverNone, true)
		c.Close()
	}
}
