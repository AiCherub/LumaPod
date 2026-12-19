// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"log"
	"strings"
	"time"

	"lumapod/core/api"
)

const (
	shutdownWaitTimeout = 2500 * time.Millisecond
	teardownFlushWait   = 250 * time.Millisecond
)

// disconnectAndWait ends any active or pending AirPlay session and waits until
// the engine publishes idle plus a short flush window so RTSP TEARDOWN reaches
// the HomePod before Wi-Fi or the process shuts down.
func disconnectAndWait(c *api.Controller, timeout, flush time.Duration) bool {
	if c == nil {
		return false
	}
	s := c.Snapshot()
	wasActive := s.Connected || s.Busy || s.Reconnecting
	if !wasActive && !s.AutoConnectWaiting {
		return false
	}
	c.Disconnect()
	if !wasActive {
		return false
	}
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		s = c.Snapshot()
		if !s.Connected && !s.Busy && !s.Reconnecting {
			if flush > 0 {
				time.Sleep(flush)
			}
			log.Printf("shutdown disconnect completed")
			return true
		}
		time.Sleep(25 * time.Millisecond)
	}
	log.Printf("shutdown disconnect timed out waiting for idle")
	return true
}

func wakefulnessIsInteractive(dumpsys string) bool {
	for _, line := range strings.Split(dumpsys, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "mWakefulness=") {
			continue
		}
		state := strings.TrimPrefix(line, "mWakefulness=")
		return state == "Awake" || state == "Dreaming"
	}
	return false
}
