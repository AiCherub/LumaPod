//go:build lumapod_magisk

// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"os/exec"
	"strings"
	"sync"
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

var (
	tvDetectOnce sync.Once
	tvDeviceFlag bool
)

func detectTvDevice() bool {
	tvDetectOnce.Do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		var features string
		if out, err := exec.CommandContext(ctx, "/system/bin/pm", "list", "features").Output(); err == nil {
			features = string(out)
		}
		chars := readAndroidProp("ro.build.characteristics")
		tvDeviceFlag = isTvFeaturesDump(features, chars)
	})
	return tvDeviceFlag
}
