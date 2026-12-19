// SPDX-License-Identifier: GPL-3.0-only
package main

import "time"

// A new connection adopts the projector's media volume. Once synchronized,
// changes from the TV remote, controller UI or HomePod all use the same scale.
type volumeLink struct {
	initialized   bool
	local, remote int
	settleUntil   time.Time
}

type volumeAction int

const (
	unchanged volumeAction = iota
	setHomePod
	setAndroid
)

func (l *volumeLink) step(now time.Time, local, remote int) volumeAction {
	if local < 0 || local > 100 || remote < 0 || remote > 100 {
		return unchanged
	}
	if !l.initialized || local != l.local {
		l.initialized = true
		l.local = local
		l.remote = remote
		l.settleUntil = now.Add(1500 * time.Millisecond)
		// Always send key changes, even when the receiver still reports a
		// previous level during rapid presses in opposite directions.
		return setHomePod
	}
	if now.Before(l.settleUntil) {
		// Ignore an in-flight GET that predates a local key event.
		if remote == local || local > 1 && remote >= local-1 && remote <= local+1 {
			l.remote = remote
		}
		return unchanged
	}
	if remote == l.remote {
		return unchanged
	}
	l.remote = remote
	// HomePod rounds some dB values down by one percentage point.
	if remote == local || local > 1 && remote >= local-1 && remote <= local+1 {
		return unchanged
	}
	return setAndroid
}
