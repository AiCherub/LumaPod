// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package tray

import (
	"image"
	"image/color"

	"lumapod/core/api"
	"lumapod/windows/internal/fluent"
)

func (m *fluentMenu) render() {
	c, t, px := m.frame, m.theme, m.px
	if m.panel != nil {
		copy(c.Pix, m.panel)
	} else {
		if m.acrylic {
			// Leave DWM's acrylic visible between the foreground elements.
			tint := t.Background
			tint.A = 28
			c.Fill(c.Rect, tint)
		} else {
			c.Panel(image.Rect(0, 0, m.width, m.height), t, true)
		}
		m.panel = append([]byte(nil), c.Pix...)
	}
	full := c.RGBA
	c.RGBA = full.SubImage(image.Rect(1, px(4), m.width-1, m.height-px(4))).(*image.RGBA)
	for i, r := range m.rows {
		y0, y1 := r.y0-m.scroll, r.y1-m.scroll
		if y1 <= c.Rect.Min.Y || y0 >= c.Rect.Max.Y {
			continue
		}
		y := (y0 + y1) / 2
		if r.kind == rowSeparator {
			c.Fill(image.Rect(px(12), y, m.width-px(12), y+1), t.Separator)
			continue
		}
		active := i == m.hoverIdx || (i == m.childIdx && m.hoverIdx < 0)
		if r.kind == rowVolumeSlider {
			offset := image.Pt(0, m.scroll)
			speaker, track := r.muteRect.Sub(offset), r.trackRect.Sub(offset)
			if active && m.hoverMute && !t.HighContrast {
				c.Round(speaker, px(4), t.Hover)
			}
			number := image.Rect(m.width-px(44), y0, m.width-px(15), y1)
			c.Volume(t, speaker, track, number, r.sliderPct, true, active && (m.hoverThumb || m.keyboard), m.draggingIdx == i)
			continue
		}
		left, right := px(39), m.width-px(15)
		textColor, iconColor := t.Text, t.Text
		font := fluent.Font{Size: 14}
		icon := r.icon
		switch r.kind {
		case rowHeading:
			font.Bold = true
			if r.checked {
				iconColor = t.Accent
			} else {
				iconColor = t.Secondary
			}
		case rowDetail:
			font.Size = 12
			textColor = t.Secondary
			y0 -= px(4)
			y1 -= px(4)
		default:
			if r.disabled {
				textColor, iconColor = t.Disabled, t.Disabled
			} else if active {
				c.Round(image.Rect(px(4), y0, m.width-px(4), y1), px(4), t.Hover)
				textColor, iconColor = t.HoverText, t.HoverText
			}
			if r.checked {
				icon = "\uE73E"
				iconColor = t.Accent
				if t.HighContrast {
					iconColor = textColor
				}
			}
			if r.kind == rowSubmenu {
				c.Text(image.Rect(m.width-px(28), y0, m.width-px(10), y1), "\uE76C", fluent.Font{Size: 11, Icon: true}, textColor, fluent.Center)
				right -= px(20)
			}
		}
		if icon != "" {
			c.Text(image.Rect(px(9), y0, px(34), y1), icon, fluent.Font{Size: 16, Icon: true}, iconColor, fluent.Center)
		}
		if len(r.swatch) > 0 && r.swatch[0] != "" {
			sw := px(33)
			if len(r.swatch) == 1 {
				sw = px(13)
			}
			sy := (y0 + y1 - px(12)) / 2
			drawSwatch(c, image.Rect(right-sw, sy, right, sy+px(12)), r.swatch)
			right -= sw + px(8)
		}
		c.Text(image.Rect(left, y0, right, y1), r.text, font, textColor, fluent.Left)
	}
	if m.maxScroll > 0 {
		h := m.height - px(20)
		bar := max(px(18), h*m.height/(m.height+m.maxScroll))
		top := px(10) + (h-bar)*m.scroll/m.maxScroll
		c.Round(image.Rect(m.width-px(4), top, m.width-px(2), top+bar), px(1), t.Secondary)
	}
	c.RGBA = full
	c.Commit()
}

func drawSwatch(c *fluent.Canvas, r image.Rectangle, colors []string) {
	for i, hx := range colors {
		col, err := api.ParseHexColor(hx)
		if err != nil {
			continue
		}
		left := r.Min.X + i*r.Dx()/len(colors)
		right := r.Min.X + (i+1)*r.Dx()/len(colors)
		fill := color.NRGBA{R: col.R, G: col.G, B: col.B, A: 255}
		// Clip the rounded shape to each band to keep the seams straight.
		full := c.RGBA
		band := image.Rect(left, r.Min.Y, right, r.Max.Y)
		if !band.Overlaps(full.Rect) {
			continue
		}
		c.RGBA = full.SubImage(band).(*image.RGBA)
		c.Round(r, c.Px(3), fill)
		c.RGBA = full
	}
}
