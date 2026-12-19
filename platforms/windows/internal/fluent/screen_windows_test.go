// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

package fluent

import (
	"os"
	"testing"

	"lumapod/core/api"
)

func TestDesktopColorsLive(t *testing.T) {
	if os.Getenv("LUMAPOD_TEST_SCREEN") != "1" {
		t.Skip("set LUMAPOD_TEST_SCREEN=1 to sample the desktop")
	}
	for range 3 {
		if _, err := api.ParsePalette(DesktopColors()); err != nil {
			t.Fatal("could not sample the desktop")
		}
	}
}
