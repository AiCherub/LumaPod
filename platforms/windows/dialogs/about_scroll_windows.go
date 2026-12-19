// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package dialogs

import (
	"image"

	"lumapod/windows/internal/fluent"
)

// Both hit targets span the whole right margin. Only the painted width
// changes on hover, so the thumb stays under the pointer while dragging.
type aboutScrollbar struct {
	track, thumb image.Rectangle
	maxScroll    int
}

func (l *aboutLayout) scrollbar() aboutScrollbar {
	limit := l.contentHeight - l.height
	pad := l.px(12)
	if limit <= 0 || l.height <= 2*pad+1 {
		return aboutScrollbar{}
	}
	track := image.Rect(l.card1.Max.X, pad, l.width, l.height-pad)
	h := min(track.Dy()-1, max(l.px(32), track.Dy()*l.height/l.contentHeight))
	top := track.Min.Y + ((track.Dy()-h)*l.scroll+limit/2)/limit
	return aboutScrollbar{
		track:     track,
		thumb:     image.Rect(track.Min.X, top, track.Max.X, top+h),
		maxScroll: limit,
	}
}

// scrollAt converts a dragged thumb's top edge back to a document offset.
func (b aboutScrollbar) scrollAt(top int) int {
	travel := b.track.Dy() - b.thumb.Dy()
	if travel <= 0 {
		return 0
	}
	offset := max(0, min(top-b.track.Min.Y, travel))
	return (offset*b.maxScroll + travel/2) / travel
}

func (b aboutScrollbar) draw(c *fluent.Canvas, t fluent.Theme, hover, dragging bool) {
	if b.thumb.Empty() {
		return
	}
	center := func(r image.Rectangle, width int) image.Rectangle {
		left := r.Min.X + (r.Dx()-width)/2
		return image.Rect(left, r.Min.Y, left+width, r.Max.Y)
	}
	width, tint := c.Px(4), t.Rail
	if t.HighContrast {
		width, tint = c.Px(8), t.Text
	} else if hover || dragging {
		rail := center(b.track, c.Px(10))
		c.Round(rail, rail.Dx()/2, withAlpha(t.Text, 18))
		width, tint = c.Px(6), t.Secondary
		if dragging {
			tint = t.Accent
		}
	}
	c.Round(center(b.thumb, width), width/2, tint)
}
