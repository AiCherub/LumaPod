// SPDX-License-Identifier: GPL-3.0-only
//go:build windows

// Package autostart manages Windows per-user launch-at-login via HKCU Run.
package autostart

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
	"lumapod/windows/i18n"
)

const (
	runKeyPath = `Software\Microsoft\Windows\CurrentVersion\Run`
	valueName  = "LumaPod"
)

// IsEnabled reports whether LumaPod is currently configured to launch at Windows login.
func IsEnabled() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()

	val, _, err := k.GetStringValue(valueName)
	if err != nil || strings.TrimSpace(val) == "" {
		return false
	}
	return true
}

// SetEnabled enables or disables launch at Windows login for the current executable.
func SetEnabled(enabled bool) error {
	if !enabled {
		k, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.SET_VALUE)
		if err != nil {
			if err == registry.ErrNotExist {
				return nil
			}
			return fmt.Errorf(i18n.T().ErrAutostartOpenRegFmt, err)
		}
		defer k.Close()
		err = k.DeleteValue(valueName)
		if err == registry.ErrNotExist {
			return nil
		}
		if err != nil {
			return fmt.Errorf(i18n.T().ErrAutostartDeleteFmt, err)
		}
		return nil
	}

	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf(i18n.T().ErrAutostartExePathFmt, err)
	}
	if resolved, err := filepath.EvalSymlinks(exePath); err == nil {
		exePath = resolved
	}
	cmd := fmt.Sprintf(`"%s" --autostart`, exePath)

	k, _, err := registry.CreateKey(registry.CURRENT_USER, runKeyPath, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf(i18n.T().ErrAutostartCreateRegFmt, err)
	}
	defer k.Close()
	if err := k.SetStringValue(valueName, cmd); err != nil {
		return fmt.Errorf(i18n.T().ErrAutostartWriteFmt, err)
	}
	return nil
}
