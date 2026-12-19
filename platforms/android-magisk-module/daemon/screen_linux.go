//go:build lumapod_magisk

// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"context"
	"io"
	"log"
	"os"
	"os/exec"
	"time"

	"lumapod/core/api"
)

type screenHelper struct {
	cmd *exec.Cmd
	in  io.WriteCloser
	out *os.File
}

func startScreenHelper(ctx context.Context, apk string) (*screenHelper, error) {
	cmd := exec.CommandContext(ctx, "/system/bin/app_process", "/system/bin", "--nice-name=lumapod-screen", "com.lumapod.magisk.DisplaySample")
	cmd.Env = append(os.Environ(), "CLASSPATH="+apk)
	cmd.Stderr = os.Stderr
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	outR, outW, err := os.Pipe()
	if err != nil {
		in.Close()
		return nil, err
	}
	cmd.Stdout = outW
	if err := cmd.Start(); err != nil {
		in.Close()
		outR.Close()
		outW.Close()
		return nil, err
	}
	outW.Close()
	return &screenHelper{cmd: cmd, in: in, out: outR}, nil
}

func (h *screenHelper) sample() ([]byte, bool, error) {
	if _, err := h.in.Write([]byte{readScreen}); err != nil {
		return nil, false, err
	}
	if err := h.out.SetReadDeadline(time.Now().Add(4 * time.Second)); err != nil {
		return nil, false, err
	}
	var status [1]byte
	if _, err := io.ReadFull(h.out, status[:]); err != nil {
		return nil, false, err
	}
	if status[0] != 0 {
		return nil, false, nil
	}
	pixels := make([]byte, screenBytes)
	if _, err := io.ReadFull(h.out, pixels); err != nil {
		return nil, false, err
	}
	return pixels, true, nil
}

func (h *screenHelper) close() {
	if h == nil {
		return
	}
	_ = h.in.Close()
	_ = h.out.Close()
	if h.cmd.Process != nil {
		_ = h.cmd.Process.Kill()
	}
	_ = h.cmd.Wait()
}

// screenLoop runs DisplaySample in a dedicated root helper only while
// lightMode == "screen", keeping volume polling in SystemLink unblocked and
// allowing FLAG_SECURE / hardware video layers to drive ambient light.
func (a *audio) screenLoop(ctx context.Context, c *api.Controller) {
	var helper *screenHelper
	defer func() { helper.close() }()
	var nextFrame time.Time
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for {
		if !a.connected.Load() || ctx.Err() != nil {
			return
		}
		wantScreen := a.screen.Load()
		wantAlbumFallback := !wantScreen && a.albumFallback.Load()
		if !wantScreen && !wantAlbumFallback {
			if helper != nil {
				helper.close()
				helper = nil
			}
			if !nextFrame.IsZero() {
				nextFrame = time.Time{}
				a.mu.Lock()
				a.status.ScreenError = ""
				a.mu.Unlock()
			}
		} else {
			now := time.Now()
			if !now.Before(nextFrame) {
				if nextFrame.IsZero() {
					nextFrame = now
				}
				nextFrame = nextFrame.Add(screenInterval)
				if !nextFrame.After(now) {
					nextFrame = now.Add(screenInterval)
				}
				message := dcat().screenUnavailable
				if helper == nil {
					var err error
					helper, err = startScreenHelper(ctx, a.apk)
					if err != nil {
						log.Printf("screen helper start: %v", err)
					}
				}
				if helper != nil {
					pixels, ok, err := helper.sample()
					if err != nil {
						if ctx.Err() == nil {
							log.Printf("screen helper read: %v", err)
						}
						helper.close()
						helper = nil
					} else if ok {
						colors, valid := screenPalette(pixels)
						clear(pixels)
						if valid && ctx.Err() == nil {
							if a.screen.Load() {
								c.UpdateScreenColors(colors)
								message = ""
							} else if a.albumFallback.Load() {
								c.UpdateAlbumFallback(colors)
								message = ""
							}
						}
					}
				}
				a.mu.Lock()
				a.status.ScreenSamples++
				a.status.ScreenError = message
				a.mu.Unlock()
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
