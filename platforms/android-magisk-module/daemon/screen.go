// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"time"

	"lumapod/core/engine/lamp"
)

const (
	screenInterval = 5 * time.Second
	screenBytes    = lamp.ScreenWidth * lamp.ScreenHeight * 3
)

func screenPalette(rgb []byte) ([3]string, bool) {
	return lamp.ScreenPalette(rgb)
}
