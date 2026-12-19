// SPDX-License-Identifier: GPL-3.0-only
//go:build lumapod_magisk

package main

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

func androidPropOps() propOps {
	return propOps{
		get: func(key string) (string, error) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			out, err := exec.CommandContext(ctx, "/system/bin/getprop", key).Output()
			if err != nil {
				return "", err
			}
			return strings.TrimSpace(string(out)), nil
		},
		set: func(key, value string) error {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			return exec.CommandContext(ctx, "/system/bin/setprop", key, value).Run()
		},
	}
}
