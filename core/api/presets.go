// SPDX-License-Identifier: GPL-3.0-only
package api

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"
)

// Preset defines one of the curated 3-color ambient-light palettes shared
// across Windows, macOS, and Android.
type Preset struct {
	ID     string    `json:"id"`
	Name   string    `json:"name"`
	Colors [3]string `json:"colors"`
}

var allPresets = []Preset{
	{ID: "aurora", Name: "极光", Colors: [3]string{"#9A75FF", "#E98BDD", "#6FBBFF"}},
	{ID: "tide", Name: "潮汐", Colors: [3]string{"#278DDA", "#5FE6DA", "#4068D6"}},
	{ID: "sunset", Name: "落日", Colors: [3]string{"#F47C60", "#FFC26E", "#D65085"}},
	{ID: "tundra", Name: "苔原", Colors: [3]string{"#62DAA5", "#CEDF85", "#419B7D"}},
	{ID: "cream", Name: "奶霜", Colors: [3]string{"#FFF0D4", "#FFFAEE", "#E8BE8A"}},
	{ID: "amber", Name: "琥珀", Colors: [3]string{"#FF9F39", "#FFD677", "#C5652D"}},
	{ID: "crimson", Name: "绯焰", Colors: [3]string{"#DA3250", "#FF8E5D", "#872454"}},
	{ID: "sakura", Name: "樱雾", Colors: [3]string{"#E684B0", "#FFD5EC", "#A95D9D"}},
	{ID: "yuzu", Name: "柚光", Colors: [3]string{"#C5DA4E", "#FFF0A0", "#77AD49"}},
	{ID: "pine", Name: "松林", Colors: [3]string{"#16745E", "#5CC785", "#83B765"}},
	{ID: "mint", Name: "薄荷", Colors: [3]string{"#31C9B2", "#A2F3D0", "#498C9F"}},
	{ID: "frost", Name: "霜蓝", Colors: [3]string{"#8CCBFF", "#DFF7FF", "#637FD4"}},
	{ID: "blues", Name: "蓝调", Colors: [3]string{"#3959D5", "#6D88FB", "#332B80"}},
	{ID: "berry", Name: "莓夜", Colors: [3]string{"#A542B2", "#F5529A", "#492B7D"}},
	{ID: "neon", Name: "霓虹", Colors: [3]string{"#F641B1", "#665EFF", "#2FE2F2"}},
	{ID: "mist", Name: "晨雾", Colors: [3]string{"#8C9EB8", "#D8E6F1", "#C7C0D9"}},
}

// Presets returns a copy of all 16 shared ambient-light presets.
func Presets() []Preset {
	out := make([]Preset, len(allPresets))
	copy(out, allPresets)
	return out
}

// FindPresetByID looks up a preset by its stable ID.
func FindPresetByID(id string) (Preset, bool) {
	for _, p := range allPresets {
		if p.ID == id {
			return p, true
		}
	}
	return Preset{}, false
}

// FindPresetByColors looks up a preset matching all three hex colors.
func FindPresetByColors(colors [3]string) (Preset, bool) {
	var norm [3]string
	for i, c := range colors {
		n, err := NormalizeHex(c)
		if err != nil {
			return Preset{}, false
		}
		norm[i] = n
	}
	for _, p := range allPresets {
		if p.Colors == norm {
			return p, true
		}
	}
	return Preset{}, false
}

// NormalizeHex validates and normalizes a color hex string to uppercase #RRGGBB.
func NormalizeHex(hex string) (string, error) {
	c, err := ParseHexColor(hex)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("#%02X%02X%02X", c.R, c.G, c.B), nil
}

// ParseHexColor parses "#RRGGBB" or "RRGGBB" into color.RGBA.
func ParseHexColor(hex string) (color.RGBA, error) {
	digits := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(digits) != 6 {
		return color.RGBA{}, fmt.Errorf("无效的颜色 %q", hex)
	}
	v, err := strconv.ParseUint(digits, 16, 24)
	if err != nil {
		return color.RGBA{}, fmt.Errorf("无效的颜色 %q", hex)
	}
	return color.RGBA{
		R: uint8(v >> 16),
		G: uint8(v >> 8),
		B: uint8(v),
		A: 255,
	}, nil
}

// ParsePalette converts 3 hex strings into [3]color.RGBA.
func ParsePalette(hex [3]string) ([3]color.RGBA, error) {
	var out [3]color.RGBA
	for i, h := range hex {
		c, err := ParseHexColor(h)
		if err != nil {
			return out, err
		}
		out[i] = c
	}
	return out, nil
}
