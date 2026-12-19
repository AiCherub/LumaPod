//go:build lumapod_magisk

// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

func readAndroidProp(key string) string {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "/system/bin/getprop", key).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func detectSystemLocale() string {
	for _, key := range []string{"persist.sys.locale", "ro.product.locale"} {
		if v := readAndroidProp(key); v != "" {
			return v
		}
	}
	if lang := readAndroidProp("persist.sys.language"); lang != "" {
		if country := readAndroidProp("persist.sys.country"); country != "" {
			return lang + "-" + country
		}
		return lang
	}
	if lang := readAndroidProp("ro.product.locale.language"); lang != "" {
		if region := readAndroidProp("ro.product.locale.region"); region != "" {
			return lang + "-" + region
		}
		return lang
	}
	return ""
}

func detectSenderName() string {
	if model := readAndroidProp("ro.product.model"); model != "" {
		return "LumaPod · " + model
	}
	return "LumaPod · Android"
}
