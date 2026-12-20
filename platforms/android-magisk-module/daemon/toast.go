// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"encoding/binary"
	"fmt"
	"strings"
	"unicode/utf8"

	"lumapod/core/api"
)

const (
	showToast     = 103
	maxToastBytes = 512
)

func connectedDeviceName(s api.Snapshot) string {
	for _, d := range s.Devices {
		if d.ID != "" && d.ID == s.ActiveDeviceID {
			if name := strings.TrimSpace(d.Name); name != "" {
				return name
			}
			if host := strings.TrimSpace(d.Host); host != "" {
				return host
			}
			break
		}
	}
	if name := strings.TrimSpace(s.ActiveDeviceName); name != "" {
		return name
	}
	return "HomePod"
}

func connectedToastTextForLocale(s api.Snapshot, locale string) string {
	return formatConnectedToast(connectedDeviceName(s), locale)
}

func connectedToastText(s api.Snapshot) string {
	return connectedToastTextForLocale(s, effectiveLocale())
}

func formatLatencyMS(ms int) string {
	if ms <= 0 {
		ms = api.LatencyLowMS
	}
	switch {
	case ms >= 1000 && ms%1000 == 0:
		return fmt.Sprintf("%d s", ms/1000)
	case ms > 1000:
		return fmt.Sprintf("%.1f s", float64(ms)/1000.0)
	default:
		return fmt.Sprintf("%d ms", ms)
	}
}

func stutterToastTextForLocale(latencyMS int, locale string) string {
	return formatStutterToast(formatLatencyMS(latencyMS), locale)
}

func stutterToastText(latencyMS int) string {
	return stutterToastTextForLocale(latencyMS, effectiveLocale())
}

func isTvFeaturesDump(featuresOut, characteristics string) bool {
	if strings.Contains(featuresOut, "android.software.leanback") {
		return true
	}
	if strings.TrimSpace(featuresOut) != "" && !strings.Contains(featuresOut, "android.hardware.touchscreen") {
		return true
	}
	for _, token := range strings.Split(strings.ToLower(characteristics), ",") {
		if strings.TrimSpace(token) == "tv" {
			return true
		}
	}
	return false
}

func trimUTF8(s string, maxBytes int) string {
	if maxBytes <= 0 || len(s) <= maxBytes {
		if maxBytes <= 0 {
			return ""
		}
		return s
	}
	n := maxBytes
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

func encodeToastRequest(message string) []byte {
	payload := trimUTF8(strings.TrimSpace(message), maxToastBytes)
	if len(payload) == 0 {
		return nil
	}
	buf := make([]byte, 3+len(payload))
	buf[0] = showToast
	binary.BigEndian.PutUint16(buf[1:3], uint16(len(payload)))
	copy(buf[3:], payload)
	return buf
}
