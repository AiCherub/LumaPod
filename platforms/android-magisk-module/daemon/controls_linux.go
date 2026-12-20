//go:build lumapod_magisk

// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"io"
	"log"
	"os"
	"time"

	"lumapod/core/api"
)

// The Java helper's stdout remains dedicated to uninterrupted PCM. Its
// stdin and fd 3 carry one request and reply at a time on a separate thread.
const (
	readVolume    = 101
	readScreen    = 102
	readPower     = 104
	powerStandby  = 0
	powerShutdown = 2
)

func sendToast(out io.Writer, in *os.File, message string) error {
	req := encodeToastRequest(message)
	if len(req) == 0 {
		return nil
	}
	if _, err := out.Write(req); err != nil {
		return err
	}
	var reply [1]byte
	if err := in.SetReadDeadline(time.Now().Add(4 * time.Second)); err != nil {
		return err
	}
	if _, err := io.ReadFull(in, reply[:]); err != nil {
		return err
	}
	if reply[0] != 0 {
		log.Printf("connect toast unavailable (status=%d)", reply[0])
	}
	return nil
}

func (a *audio) controls(ctx context.Context, c *api.Controller, out io.Writer, in *os.File, toastText string) error {
	request := func(code byte) (int, error) {
		if _, err := out.Write([]byte{code}); err != nil {
			return -1, err
		}
		var reply [1]byte
		if err := in.SetReadDeadline(time.Now().Add(4 * time.Second)); err != nil {
			return -1, err
		}
		_, err := io.ReadFull(in, reply[:])
		return int(reply[0]), err
	}
	if toastText != "" && a.connected.Load() && ctx.Err() == nil {
		if err := sendToast(out, in, toastText); err != nil {
			return err
		}
	}
	var link volumeLink
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		if !a.connected.Load() || ctx.Err() != nil {
			return nil
		}
		if pending := a.takePendingToast(); pending != "" {
			if err := sendToast(out, in, pending); err != nil {
				return err
			}
		}
		if power, err := request(readPower); err != nil {
			return err
		} else if power == powerShutdown {
			a.markShutdown()
			log.Printf("system shutdown detected, disconnecting active session")
			disconnectAndWait(c, shutdownWaitTimeout, teardownFlushWait)
			return nil
		} else if power == powerStandby {
			a.enterStandby(c)
			return nil
		}
		local, err := request(readVolume)
		if err != nil {
			return err
		}
		remote := int(a.remoteVolume.Load())
		if !a.connected.Load() || ctx.Err() != nil {
			return nil
		}
		now := time.Now()
		switch link.step(now, local, remote) {
		case setHomePod:
			c.SetVolume(float64(local))
		case setAndroid:
			// Use the actual quantized result for the next comparison. This
			// avoids echoing a rounded Android volume back to the receiver.
			local, err = request(byte(remote))
			if err != nil {
				return err
			}
			if local <= 100 {
				link.local = local
			}
		}
		a.mu.Lock()
		a.status.VolumeLinked = local <= 100
		if local <= 100 {
			a.status.SystemVolume = local
		}
		a.mu.Unlock()
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}
