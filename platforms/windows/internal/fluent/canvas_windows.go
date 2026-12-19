// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package fluent

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"strconv"
	"strings"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	gdi32         = windows.NewLazySystemDLL("gdi32.dll")
	createDC      = gdi32.NewProc("CreateCompatibleDC")
	deleteDC      = gdi32.NewProc("DeleteDC")
	createDIB     = gdi32.NewProc("CreateDIBSection")
	selectObject  = gdi32.NewProc("SelectObject")
	deleteObject  = gdi32.NewProc("DeleteObject")
	createFont    = gdi32.NewProc("CreateFontW")
	setBkMode     = gdi32.NewProc("SetBkMode")
	setTextColor  = gdi32.NewProc("SetTextColor")
	flush         = gdi32.NewProc("GdiFlush")
	bitBlt        = gdi32.NewProc("BitBlt")
	drawText      = user32.NewProc("DrawTextW")
	updateLayered = user32.NewProc("UpdateLayeredWindow")

	uiFontMu   sync.RWMutex
	uiFontName = "Segoe UI"
)

// SetUIFont sets the Windows UI font face used for non-icon text rendered by Canvas.
func SetUIFont(face string) {
	face = strings.TrimSpace(face)
	if face == "" {
		face = "Segoe UI"
	}
	uiFontMu.Lock()
	uiFontName = face
	uiFontMu.Unlock()
}

// UIFont returns the currently configured Windows UI font face.
func UIFont() string {
	uiFontMu.RLock()
	defer uiFontMu.RUnlock()
	return uiFontName
}

type Font struct {
	Size       int // DIPs
	Bold, Icon bool
}

const (
	Left   = 0
	Center = 1
	Right  = 2
)

type fontCacheKey struct {
	Font
	face string
}

// Canvas owns one top-down 32-bit DIB. Draw into the premultiplied RGBA
// image, then Commit once before presenting or fading the same pixels.
type Canvas struct {
	*image.RGBA
	Scale        float64
	dc, bmp, old uintptr
	bits         []byte
	mask         []byte
	fonts        map[fontCacheKey]uintptr
}

func NewCanvas(width, height int, scale float64) *Canvas {
	if width < 1 || height < 1 {
		return nil
	}
	dc, _, _ := createDC.Call(0)
	if dc == 0 {
		return nil
	}
	// BITMAPINFOHEADER, BI_RGB, 1 plane, 32 bpp.
	header := [10]int32{40, int32(width), -int32(height), 1 | (32 << 16)}
	var pixels unsafe.Pointer
	bmp, _, _ := createDIB.Call(dc, uintptr(unsafe.Pointer(&header)), 0, uintptr(unsafe.Pointer(&pixels)), 0, 0)
	if bmp == 0 || pixels == nil {
		deleteDC.Call(dc)
		return nil
	}
	old, _, _ := selectObject.Call(dc, bmp)
	setBkMode.Call(dc, 1) // TRANSPARENT
	setTextColor.Call(dc, 0xffffff)
	return &Canvas{RGBA: image.NewRGBA(image.Rect(0, 0, width, height)), Scale: scale,
		dc: dc, bmp: bmp, old: old, bits: unsafe.Slice((*byte)(pixels), width*height*4), fonts: make(map[fontCacheKey]uintptr)}
}

func (c *Canvas) Close() {
	if c == nil || c.dc == 0 {
		return
	}
	selectObject.Call(c.dc, c.old)
	deleteObject.Call(c.bmp)
	deleteDC.Call(c.dc)
	for _, f := range c.fonts {
		deleteObject.Call(f)
	}
	c.dc = 0
	c.bits = nil
}

func (c *Canvas) Px(v float64) int { return int(math.Round(v * c.Scale)) }

func (c *Canvas) font(key Font) uintptr {
	face := UIFont()
	weight := uintptr(400)
	if key.Bold {
		weight = 600
	}
	if key.Icon {
		face = "Segoe MDL2 Assets"
		if build >= 22000 {
			face = "Segoe Fluent Icons"
		}
	}
	ck := fontCacheKey{Font: key, face: face}
	if f := c.fonts[ck]; f != 0 {
		return f
	}
	name, _ := windows.UTF16PtrFromString(face)
	h, _, _ := createFont.Call(uintptr(-c.Px(float64(key.Size))), 0, 0, 0, weight, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(name)))
	c.fonts[ck] = h
	return h
}

// GDI text writes invalid alpha and ClearType assumes an opaque background.
// Rasterize white-on-black grayscale coverage, then composite the mask in Go.
func (c *Canvas) Text(r image.Rectangle, s string, key Font, tint color.NRGBA, align uintptr) {
	const flags = 0x04 | 0x20 | 0x800 | 0x8000 // VCENTER, SINGLELINE, NOPREFIX, END_ELLIPSIS
	c.drawTextFlags(r, s, key, tint, flags|align)
}

// TextWrap renders word-wrapped multiline text clipped to r.
func (c *Canvas) TextWrap(r image.Rectangle, s string, key Font, tint color.NRGBA, align uintptr) {
	const flags = 0x10 | 0x800 // WORDBREAK, NOPREFIX
	c.drawTextFlags(r, s, key, tint, flags|align)
}

// MeasureWrapHeight returns the pixel height required to render s wrapped within width.
func MeasureWrapHeight(width int, scale float64, s string, key Font) int {
	if width < 1 || s == "" {
		return 0
	}
	c := NewCanvas(1, 1, scale)
	if c == nil {
		return 0
	}
	defer c.Close()
	str, err := windows.UTF16PtrFromString(s)
	if err != nil {
		return 0
	}
	rc := [4]int32{0, 0, int32(width), 0}
	old, _, _ := selectObject.Call(c.dc, c.font(key))
	const flags = 0x10 | 0x400 | 0x800 // WORDBREAK, CALCRECT, NOPREFIX
	drawText.Call(c.dc, uintptr(unsafe.Pointer(str)), ^uintptr(0), uintptr(unsafe.Pointer(&rc)), flags)
	selectObject.Call(c.dc, old)
	return int(rc[3] - rc[1])
}

func (c *Canvas) drawTextFlags(r image.Rectangle, s string, key Font, tint color.NRGBA, flags uintptr) {
	if s == "" || r.Empty() || !r.Overlaps(c.Bounds()) {
		return
	}
	w, h := min(r.Dx(), c.Rect.Dx()), min(r.Dy(), c.Rect.Dy())
	str, err := windows.UTF16PtrFromString(s)
	if err != nil {
		return
	}
	for y := 0; y < h; y++ {
		clear(c.bits[y*c.Stride : y*c.Stride+4*w])
	}
	rc := [4]int32{0, 0, int32(w), int32(h)}
	old, _, _ := selectObject.Call(c.dc, c.font(key))
	drawText.Call(c.dc, uintptr(unsafe.Pointer(str)), ^uintptr(0), uintptr(unsafe.Pointer(&rc)), flags)
	selectObject.Call(c.dc, old)
	flush.Call()
	if cap(c.mask) < w*h {
		c.mask = make([]byte, w*h)
	}
	mask := &image.Alpha{Pix: c.mask[:w*h], Stride: w, Rect: image.Rect(0, 0, w, h)}
	for y := 0; y < h; y++ {
		row := c.bits[y*c.Stride:]
		for x := 0; x < w; x++ {
			mask.Pix[y*w+x] = byte((int(row[x*4]) + 2*int(row[x*4+1]) + int(row[x*4+2]) + 2) / 4)
		}
	}
	draw.DrawMask(c.RGBA, r, image.NewUniform(tint), image.Point{}, mask, image.Point{}, draw.Over)
}

func (c *Canvas) Fill(r image.Rectangle, col color.NRGBA) {
	draw.Draw(c.RGBA, r, image.NewUniform(col), image.Point{}, draw.Over)
}

// Round composites an antialiased rounded rectangle. Only the small corner
// areas require a distance calculation, even on a large high-DPI menu.
func (c *Canvas) Round(r image.Rectangle, radius int, col color.NRGBA) {
	if r.Empty() {
		return
	}
	n := min(radius, r.Dx()/2, r.Dy()/2)
	if n <= 0 {
		c.Fill(r, col)
		return
	}
	x0, y0, x1, y1 := r.Min.X, r.Min.Y, r.Max.X, r.Max.Y
	c.Fill(image.Rect(x0, y0+n, x1, y1-n), col)
	c.Fill(image.Rect(x0+n, y0, x1-n, y0+n), col)
	c.Fill(image.Rect(x0+n, y1-n, x1-n, y1), col)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			d := math.Hypot(float64(n-x)-0.5, float64(n-y)-0.5)
			alpha := uint8(math.Round(float64(col.A) * min(1, max(0, float64(n)+0.5-d))))
			if alpha == 0 {
				continue
			}
			a := col
			a.A = alpha
			c.blend(x0+x, y0+y, a)
			c.blend(x1-1-x, y0+y, a)
			c.blend(x0+x, y1-1-y, a)
			c.blend(x1-1-x, y1-1-y, a)
		}
	}
}

// StrokeRound composites a 1px antialiased rounded rectangle outline without filling the interior.
func (c *Canvas) StrokeRound(r image.Rectangle, radius int, col color.NRGBA) {
	if r.Dx() < 2 || r.Dy() < 2 || col.A == 0 {
		return
	}
	n := min(radius, r.Dx()/2, r.Dy()/2)
	x0, y0, x1, y1 := r.Min.X, r.Min.Y, r.Max.X, r.Max.Y
	if n <= 0 {
		c.Fill(image.Rect(x0, y0, x1, y0+1), col)
		c.Fill(image.Rect(x0, y1-1, x1, y1), col)
		c.Fill(image.Rect(x0, y0+1, x0+1, y1-1), col)
		c.Fill(image.Rect(x1-1, y0+1, x1, y1-1), col)
		return
	}
	c.Fill(image.Rect(x0+n, y0, x1-n, y0+1), col)
	c.Fill(image.Rect(x0+n, y1-1, x1-n, y1), col)
	c.Fill(image.Rect(x0, y0+n, x0+1, y1-n), col)
	c.Fill(image.Rect(x1-1, y0+n, x1, y1-n), col)
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			d := math.Hypot(float64(n-x)-0.5, float64(n-y)-0.5)
			outer := min(1, max(0, float64(n)+0.5-d))
			inner := min(1, max(0, float64(n)-0.5-d))
			cov := outer - inner
			if cov <= 0 {
				continue
			}
			a := col
			a.A = uint8(math.Round(float64(col.A) * cov))
			if a.A == 0 {
				continue
			}
			c.blend(x0+x, y0+y, a)
			c.blend(x1-1-x, y0+y, a)
			c.blend(x0+x, y1-1-y, a)
			c.blend(x1-1-x, y1-1-y, a)
		}
	}
}

func (c *Canvas) blend(x, y int, src color.NRGBA) {
	if !image.Pt(x, y).In(c.Rect) {
		return
	}
	dst := c.RGBAAt(x, y)
	a := uint32(src.A)
	over := func(v, d byte) byte { return byte((uint32(v)*a + uint32(d)*(255-a) + 127) / 255) }
	c.SetRGBA(x, y, color.RGBA{over(src.R, dst.R), over(src.G, dst.G), over(src.B, dst.B), over(255, dst.A)})
}

// Panel paints the fallback material for layered windows. Its center must
// remain translucent, so the border is a ring, not a solid backing plate.
func (c *Canvas) Panel(r image.Rectangle, t Theme, shadow bool) {
	rad := c.Px(8)
	if shadow && !t.HighContrast {
		spread := c.Px(10)
		offset := c.Px(3)
		for y := c.Rect.Min.Y; y < c.Rect.Max.Y; y++ {
			for x := c.Rect.Min.X; x < c.Rect.Max.X; x++ {
				dx := max(r.Min.X+rad-x, x+1-r.Max.X+rad, 0)
				dy := max(r.Min.Y+rad-y+offset, y+1-r.Max.Y+rad-offset, 0)
				if dx == 0 && dy == 0 {
					continue
				}
				d := math.Hypot(float64(dx), float64(dy)) - float64(rad)
				if d < float64(spread) {
					f := 1 - max(d, 0)/float64(spread)
					c.SetRGBA(x, y, color.RGBA{A: uint8(57 * f * f)})
				}
			}
		}
	}
	bg := t.Background
	if t.Transparent {
		bg.A = 232
	}
	c.Round(r, rad, t.Border)
	inner := r.Inset(1)
	// Clear the center before filling it, keeping the one-pixel rounded rim.
	for y := inner.Min.Y; y < inner.Max.Y; y++ {
		dy := max(r.Min.Y+rad-y, y+1-r.Max.Y+rad, 0)
		dx := 0
		if dy > 0 {
			dx = rad - 1 - int(math.Sqrt(float64((rad-1)*(rad-1)-dy*dy)))
		}
		clear(c.Pix[c.PixOffset(inner.Min.X+dx, y):c.PixOffset(inner.Max.X-dx, y)])
	}
	c.Round(inner, rad-1, bg)
}

func (c *Canvas) Commit() {
	for i := 0; i < len(c.Pix); i += 4 {
		c.bits[i], c.bits[i+1], c.bits[i+2], c.bits[i+3] = c.Pix[i+2], c.Pix[i+1], c.Pix[i], c.Pix[i+3]
	}
}

func (c *Canvas) Paint(dc uintptr) {
	bitBlt.Call(dc, 0, 0, uintptr(c.Rect.Dx()), uintptr(c.Rect.Dy()), c.dc, 0, 0, 0x00cc0020)
	flush.Call()
}

func (c *Canvas) Present(hwnd uintptr, pos image.Point, alpha byte) bool {
	dst := [2]int32{int32(pos.X), int32(pos.Y)}
	src := [2]int32{}
	size := [2]int32{int32(c.Rect.Dx()), int32(c.Rect.Dy())}
	blend := [4]byte{0, 0, alpha, 1} // AC_SRC_OVER, AC_SRC_ALPHA
	ok, _, _ := updateLayered.Call(hwnd, 0, uintptr(unsafe.Pointer(&dst)), uintptr(unsafe.Pointer(&size)), c.dc,
		uintptr(unsafe.Pointer(&src)), 0, uintptr(unsafe.Pointer(&blend)), 2)
	return ok != 0
}

// Volume draws the same speaker and scale in the menu and the passive OSD.
func (c *Canvas) Volume(t Theme, speaker, track, number image.Rectangle, pct int, interactive, hover, drag bool) {
	pct = max(0, min(100, pct))
	glyph := "\uE74F"
	switch {
	case pct > 66:
		glyph = "\uE995"
	case pct > 33:
		glyph = "\uE994"
	case pct > 0:
		glyph = "\uE993"
	}
	c.Text(speaker, glyph, Font{Size: 18, Icon: true}, t.Text, Center)
	c.Text(number, strconv.Itoa(pct), Font{Size: 14}, t.Text, Right)
	cy := (track.Min.Y + track.Max.Y) / 2
	cx := track.Min.X + (track.Dx()*pct+50)/100
	h := c.Px(4)
	y := cy - h/2
	c.Round(image.Rect(track.Min.X, y, track.Max.X, y+h), h/2, t.Rail)
	if pct > 0 {
		c.Round(image.Rect(track.Min.X, y, max(cx, track.Min.X+h), y+h), h/2, t.Accent)
	}
	if !interactive {
		return
	}
	circle := func(rad int, col color.NRGBA) {
		c.Round(image.Rect(cx-rad, cy-rad, cx+rad, cy+rad), rad, col)
	}
	circle(c.Px(10), t.Border)
	circle(c.Px(10)-1, t.Thumb)
	radius := 5.0
	if drag {
		radius = 4
	} else if hover {
		radius = 6
	}
	circle(c.Px(radius), t.Accent)
}
