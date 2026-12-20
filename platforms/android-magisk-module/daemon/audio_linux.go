// SPDX-License-Identifier: GPL-3.0-only
//go:build lumapod_magisk

package main

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"lumapod/core/api"
	"lumapod/core/engine/capture"
)

type status struct {
	Route         string `json:"route"`
	Frames        uint64 `json:"frames"`
	SignalFrames  uint64 `json:"signalFrames"`
	Error         string `json:"audioError,omitempty"`
	VolumeLinked  bool   `json:"volumeLinked"`
	SystemVolume  int    `json:"systemVolume"`
	ScreenSamples uint64 `json:"screenSamples"`
	ScreenError   string `json:"screenError,omitempty"`
}

type audio struct {
	apk           string
	source        *capture.ExternalSource
	mu            sync.Mutex
	status         status
	last           time.Time
	standbyTarget  string
	pendingToast   string
	connected      atomic.Bool
	remoteVolume   atomic.Int32
	lastStutterSeq atomic.Uint64
	screen         atomic.Bool
	albumFallback atomic.Bool
	shuttingDown  atomic.Bool
	changed       chan struct{}
}

func (a *audio) markShutdown() {
	a.shuttingDown.Store(true)
	a.mu.Lock()
	a.standbyTarget = ""
	a.mu.Unlock()
}

func (a *audio) clearStandby() {
	a.shuttingDown.Store(false)
	a.mu.Lock()
	a.standbyTarget = ""
	a.mu.Unlock()
}

func (a *audio) enterStandby(c *api.Controller) {
	snap := c.Snapshot()
	if !a.shuttingDown.Load() && snap.AutoConnectLast {
		target := snap.ActiveDeviceID
		if target == "" {
			target = snap.LastConnectedID
		}
		a.mu.Lock()
		a.standbyTarget = target
		a.mu.Unlock()
	}
	log.Printf("display asleep, disconnecting active session")
	disconnectAndWait(c, shutdownWaitTimeout, teardownFlushWait)
}

func isDisplayInteractive(ctx context.Context) bool {
	c, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(c, "/system/bin/dumpsys", "power").Output()
	if err != nil {
		return false
	}
	return wakefulnessIsInteractive(string(out))
}

func hasIPv4Route(ctx context.Context) bool {
	c, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if out, err := exec.CommandContext(c, "/system/bin/ip", "-4", "route", "show").Output(); err == nil && strings.Contains(string(out), " src ") {
		return true
	}
	if out, err := exec.CommandContext(c, "/system/bin/ip", "-4", "addr", "show", "scope", "global").Output(); err == nil && strings.Contains(string(out), " inet ") {
		return true
	}
	return false
}

func (a *audio) resumeFromStandby(ctx context.Context, c *api.Controller, targetID string) {
	if targetID == "" {
		return
	}
	log.Printf("display awake, scheduling auto-reconnect to %s", targetID)
	routeDeadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(routeDeadline) {
		if ctx.Err() != nil || a.shuttingDown.Load() || hasIPv4Route(ctx) {
			break
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
	c.Refresh()
	deadline := time.Now().Add(60 * time.Second)
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		if ctx.Err() != nil || a.shuttingDown.Load() {
			return
		}
		s := c.Snapshot()
		if !s.AutoConnectLast || s.Connected || s.Busy || s.Reconnecting || s.Pairing != nil {
			return
		}
		for _, d := range s.Devices {
			if d.ID == targetID && (d.Online || d.Manual) {
				if err := c.Connect(targetID); err != nil {
					log.Printf("standby wake reconnect: %v", err)
				}
				return
			}
		}
		if !time.Now().Before(deadline) {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Keep the engine event loop independent of app_process startup and shutdown.
func (a *audio) onChange(s api.Snapshot) {
	a.remoteVolume.Store(int32(math.Round(s.ActiveVolume)))
	a.screen.Store(s.Connected && s.LightMode == api.LightModeScreen)
	a.albumFallback.Store(s.Connected && s.LightMode == api.LightModeAlbum && (s.Track == nil || !s.Track.HasArtwork))
	if a.connected.Swap(s.Connected) != s.Connected {
		select {
		case a.changed <- struct{}{}:
		default:
		}
	}
	if s.StutterAlertSeq > 0 {
		prev := a.lastStutterSeq.Load()
		if s.StutterAlertSeq > prev && a.lastStutterSeq.CompareAndSwap(prev, s.StutterAlertSeq) {
			go a.dispatchStutterAlert(s.LatencyMS)
		}
	}
}

func (a *audio) queueToast(message string) {
	if strings.TrimSpace(message) == "" {
		return
	}
	a.mu.Lock()
	a.pendingToast = message
	a.mu.Unlock()
}

func (a *audio) takePendingToast() string {
	a.mu.Lock()
	msg := a.pendingToast
	a.pendingToast = ""
	a.mu.Unlock()
	return msg
}

func (a *audio) dispatchStutterAlert(latencyMS int) {
	if detectTvDevice() {
		a.queueToast(stutterToastText(latencyMS))
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(
		ctx,
		"/system/bin/am",
		"broadcast",
		"--user", "current",
		"-n", "com.lumapod/.service.StutterNoticeReceiver",
		"-a", "com.lumapod.action.STUTTER_NOTICE",
		"--ei", "latencyMs", strconv.Itoa(latencyMS),
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		log.Printf("stutter notification broadcast failed (%v: %s), falling back to toast", err, strings.TrimSpace(string(out)))
		a.queueToast(stutterToastText(latencyMS))
	}
}

func (a *audio) snapshot() status {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.status
}

// Never take the local sink until AirPlay is actually streaming. Killing
// app_process also lets AudioService's Binder death handler remove the mix.
func (a *audio) run(ctx context.Context, c *api.Controller) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	var result chan error
	var cancel context.CancelFunc
	stopping := false
	lastWakeCheck := time.Time{}
	for {
		select {
		case <-ctx.Done():
			if result != nil {
				cancel()
				<-result
			}
			return
		case err := <-result:
			cancel()
			result = nil
			a.mu.Lock()
			a.status.Route = ""
			a.status.VolumeLinked = false
			a.status.ScreenError = ""
			if !stopping {
				log.Printf("capture failed: %v", err)
				a.status.Error = dcat().audioCaptureFailed
			}
			a.mu.Unlock()
			if !stopping {
				c.Disconnect()
				continue
			}
			stopping = false
		case <-a.changed:
			// Reconcile against the latest state after coalescing updates.
		case <-ticker.C:
			if result == nil && !a.connected.Load() {
				a.mu.Lock()
				target := a.standbyTarget
				a.mu.Unlock()
				if target != "" && !a.shuttingDown.Load() && time.Since(lastWakeCheck) >= 2*time.Second {
					lastWakeCheck = time.Now()
					if isDisplayInteractive(ctx) {
						a.mu.Lock()
						if a.standbyTarget == target {
							a.standbyTarget = ""
						} else {
							target = ""
						}
						a.mu.Unlock()
						if target != "" {
							go a.resumeFromStandby(ctx, c, target)
						}
					}
				}
				continue
			}
		}
		connected := a.connected.Load()
		if result == nil {
			if !connected {
				continue
			}
			snap := c.Snapshot()
			if !snap.Connected {
				continue
			}
			a.mu.Lock()
			a.status = status{}
			a.last = time.Now()
			a.mu.Unlock()
			result, cancel = a.launch(ctx, c, connectedToastText(snap))
			continue
		}
		if !connected {
			stopping = true
			cancel()
			continue
		}
		a.mu.Lock()
		stalled := time.Since(a.last) > 6*time.Second
		a.mu.Unlock()
		if stalled {
			cancel()
		}
	}
}

func (a *audio) launch(ctx context.Context, c *api.Controller, toastText string) (chan error, context.CancelFunc) {
	child, cancel := context.WithCancel(ctx)
	result := make(chan error, 1)
	go func() { result <- a.record(child, c, toastText) }()
	return result, cancel
}

func (a *audio) record(ctx context.Context, c *api.Controller, toastText string) error {
	restoreProps := applyLoopbackPropOverrides(androidPropOps())
	defer restoreProps()

	// Prefer Android shell UID (2000), which has CAPTURE_AUDIO_OUTPUT and MODIFY_AUDIO_ROUTING
	// without granting root to the audio helper. If a hardened OEM ROM restricts shell recording
	// before audio streaming even starts, fall back once to root UID (0).
	started, err := a.recordWithCredential(ctx, c, toastText, &syscall.Credential{Uid: 2000, Gid: 2000, Groups: []uint32{1007, 3003}})
	if err != nil && !started && ctx.Err() == nil {
		log.Printf("shell audio helper failed to start (%v), retrying as root", err)
		_, err = a.recordWithCredential(ctx, c, toastText, nil)
	}
	return err
}

func (a *audio) recordWithCredential(ctx context.Context, c *api.Controller, toastText string, cred *syscall.Credential) (bool, error) {
	cmd := exec.CommandContext(ctx, "/system/bin/app_process", "/system/bin", "--nice-name=lumapod-audio", "com.lumapod.magisk.Playback")
	cmd.Env = append(os.Environ(), "CLASSPATH="+a.apk)
	cmd.Stderr = os.Stderr
	if cred != nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{Credential: cred}
	}
	replies, writer, err := os.Pipe()
	if err != nil {
		return false, err
	}
	defer replies.Close()
	defer writer.Close()
	cmd.ExtraFiles = []*os.File{writer}
	requests, err := cmd.StdinPipe()
	if err != nil {
		return false, err
	}
	defer requests.Close()
	in, err := cmd.StdoutPipe()
	if err != nil {
		return false, err
	}
	if err = cmd.Start(); err != nil {
		return false, err
	}
	writer.Close()
	var controls sync.WaitGroup
	controlCtx, stop := context.WithCancel(ctx)
	defer func() {
		stop()
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		controls.Wait()
	}()
	var flag [1]byte
	if _, err = io.ReadFull(in, flag[:]); err != nil {
		return false, err
	}
	route := ""
	switch flag[0] {
	case 1:
		route = "policy"
	case 2:
		route = "submix"
	default:
		return false, fmt.Errorf("unexpected PCM header %d", flag[0])
	}
	log.Printf("route=%s 48000 Hz stereo", route)
	controls.Add(2)
	go func() {
		defer controls.Done()
		if err := a.controls(controlCtx, c, requests, replies, toastText); err != nil && controlCtx.Err() == nil {
			a.mu.Lock()
			a.status.VolumeLinked = false
			a.status.ScreenError = dcat().controlChannelUnavailable
			a.mu.Unlock()
			log.Printf("system controls: %v", err)
		}
	}()
	go func() {
		defer controls.Done()
		a.screenLoop(controlCtx, c)
	}()
	var block [1920]byte
	var samples [960]int16
	for {
		if _, err = io.ReadFull(in, block[:]); err != nil {
			return true, errors.Join(err, ctx.Err())
		}
		signal := false
		for i := range samples {
			samples[i] = int16(binary.LittleEndian.Uint16(block[i*2:]))
			if samples[i] > 3 || samples[i] < -3 {
				signal = true
			}
		}
		a.source.PushPCM(samples[:], 48000)
		a.mu.Lock()
		a.status.Route = route
		a.status.Frames += 480
		if signal {
			a.status.SignalFrames += 480
		}
		a.last = time.Now()
		a.mu.Unlock()
	}
}
