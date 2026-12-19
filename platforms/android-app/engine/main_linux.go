//go:build linux && lumapod_android_app

// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bufio"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"lumapod/core/api"
	"lumapod/core/engine/airplay/creds"
	"lumapod/core/engine/capture"
)

type lineWriter struct {
	mu  sync.Mutex
	out io.Writer
}

func (w *lineWriter) WriteJSON(v any) {
	data, err := json.Marshal(v)
	if err != nil {
		return
	}
	data = append(data, '\n')
	w.mu.Lock()
	_, _ = w.out.Write(data)
	w.mu.Unlock()
}

func main() {
	log.SetOutput(os.Stderr)
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	syscall.Umask(0077)

	writer := &lineWriter{out: os.Stdout}
	reader := bufio.NewScanner(os.Stdin)
	reader.Buffer(make([]byte, 64*1024), 16*1024*1024)

	if !reader.Scan() {
		log.Printf("engine: stdin closed before init")
		return
	}
	var initMsg inboundMsg
	if err := json.Unmarshal(reader.Bytes(), &initMsg); err != nil || initMsg.Action != "init" {
		writer.WriteJSON(outboundMsg{Type: "error", Error: engCat().invalidInit})
		os.Exit(2)
	}
	loc := setEngineLocale(initMsg.Locale)
	key, err := hex.DecodeString(initMsg.VaultKeyHex)
	if err != nil || len(key) != 32 {
		clear(key)
		writer.WriteJSON(outboundMsg{Type: "error", Error: engCat().invalidVaultKey})
		os.Exit(2)
	}
	if err := creds.InitAppVaultKey(key); err != nil {
		clear(key)
		writer.WriteJSON(outboundMsg{Type: "error", Error: engErrf(engCat().initVaultFailed, err)})
		os.Exit(2)
	}
	clear(key)

	extAudio := capture.NewExternalSource("Android AudioPlaybackCapture", 48000)
	pcmSrv, err := startPCMServer(extAudio)
	if err != nil {
		writer.WriteJSON(outboundMsg{Type: "error", Error: engErrf(engCat().pcmStartFailed, err)})
		os.Exit(2)
	}
	defer pcmSrv.Close()

	var screenSamples atomic.Uint64
	emitSnapshot := func(snap api.Snapshot) {
		s := snap
		writer.WriteJSON(outboundMsg{
			Type:          "snapshot",
			Snapshot:      &s,
			PCMFrames:     pcmSrv.frames.Load(),
			SignalFrames:  pcmSrv.signalFrames.Load(),
			ScreenSamples: screenSamples.Load(),
		})
	}

	ctrl, err := api.NewController(api.Options{
		DataDir:           initMsg.DataDir,
		SenderName:        initMsg.SenderName,
		Locale:            loc,
		ExternalAudio:     extAudio,
		AutoConnectWindow: 60 * time.Second,
		OnChange:          emitSnapshot,
	})
	if err != nil {
		writer.WriteJSON(outboundMsg{Type: "error", Error: engErrf(engCat().ctrlInitFailed, err)})
		os.Exit(2)
	}
	if err := ctrl.Start(); err != nil {
		writer.WriteJSON(outboundMsg{Type: "error", Error: engErrf(engCat().engineStartFail, err)})
		os.Exit(2)
	}

	initialSnap := ctrl.Snapshot()
	writer.WriteJSON(outboundMsg{
		Type:      "ready",
		PCMSocket: pcmSrv.name,
		Snapshot:  &initialSnap,
		Presets:   api.PresetsForLocale(loc),
	})

	sigCh := make(chan os.Signal, 2)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	stopDone := make(chan struct{})
	go func() {
		select {
		case <-sigCh:
			_ = os.Stdin.Close()
		case <-stopDone:
		}
	}()

	for reader.Scan() {
		raw := reader.Bytes()
		if len(raw) == 0 {
			continue
		}
		var msg inboundMsg
		if err := json.Unmarshal(raw, &msg); err != nil {
			writer.WriteJSON(outboundMsg{Type: "error", Error: engCat().invalidCmdFormat})
			continue
		}
		if msg.Action == "shutdown" {
			break
		}
		logs, err := dispatchCommand(ctrl, msg, &screenSamples)
		if err != nil {
			writer.WriteJSON(outboundMsg{
				Type:      "error",
				RequestID: msg.RequestID,
				Error:     err.Error(),
			})
			continue
		}
		if msg.Action == "readLogs" {
			writer.WriteJSON(outboundMsg{
				Type:      "logs",
				RequestID: msg.RequestID,
				Logs:      logs,
			})
			continue
		}
		if msg.Action == "snapshot" || msg.Action == "setLocale" {
			emitSnapshot(ctrl.Snapshot())
		}
	}

	close(stopDone)
	if snap := ctrl.Snapshot(); snap.Busy || snap.Connected {
		ctrl.Disconnect()
		deadline := time.Now().Add(600 * time.Millisecond)
		for time.Now().Before(deadline) {
			s := ctrl.Snapshot()
			if !s.Busy && !s.Connected {
				break
			}
			time.Sleep(30 * time.Millisecond)
		}
	}
	ctrl.Stop()
}
