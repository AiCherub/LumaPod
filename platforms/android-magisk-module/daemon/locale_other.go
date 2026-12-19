//go:build !lumapod_magisk

// SPDX-License-Identifier: GPL-3.0-only
package main

import "os"

func detectSystemLocale() string {
	return os.Getenv("LUMAPOD_LOCALE")
}
