// SPDX-License-Identifier: GPL-3.0-only
//go:build lumapod_magisk

package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
	"lumapod/core/api"
	"lumapod/core/engine/airplay/creds"
	"lumapod/core/engine/capture"
)

const socket = "@local.lumapod.control"
const dataDir = "/data/adb/lumapod"

type response struct {
	api.Snapshot
	status
	Presets      []api.Preset `json:"presets"`
	CommandError string       `json:"commandError,omitempty"`
	Logs         string       `json:"logs,omitempty"`
	Backend      string       `json:"backend"`
}

func allowed(conn *net.UnixConn, appUID uint32) bool {
	fd, err := conn.SyscallConn()
	if err != nil {
		return false
	}
	var peer *unix.Ucred
	err = fd.Control(func(raw uintptr) { peer, _ = unix.GetsockoptUcred(int(raw), unix.SOL_SOCKET, unix.SO_PEERCRED) })
	return err == nil && peer != nil && (peer.Uid == 0 || peer.Uid == appUID)
}

func serve(conn *net.UnixConn, c *api.Controller, a *audio) {
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(8 * time.Second))
	scanner := bufio.NewScanner(io.LimitReader(conn, 16*1024*1024))
	scanner.Buffer(make([]byte, 64*1024), 16*1024*1024)
	if !scanner.Scan() {
		return
	}
	raw := scanner.Bytes()
	var meta struct {
		Action string `json:"action"`
	}
	if json.Unmarshal(raw, &meta) == nil {
		switch meta.Action {
		case "shutdown":
			a.markShutdown()
		case "connect", "disconnect":
			a.clearStandby()
		}
	}
	c.SetLocale(effectiveLocale())
	logs, err := handleCommand(c, raw)
	loc := effectiveLocale()
	c.SetLocale(loc)
	r := response{Snapshot: c.Snapshot(), status: a.snapshot(), Presets: api.PresetsForLocale(loc), Logs: logs, Backend: "magisk"}
	if err != nil {
		r.CommandError = err.Error()
	}
	// ExternalSource is attached even when the real AudioRecord is idle.
	r.CaptureRunning = r.Route != ""
	_ = json.NewEncoder(conn).Encode(r)
}

// Root-only diagnostics use the same restricted command set as the UI.
func ctl() error {
	conn, err := net.DialTimeout("unix", socket, 2*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	if !allowed(conn.(*net.UnixConn), 0) {
		return fmt.Errorf("untrusted socket")
	}
	conn.SetDeadline(time.Now().Add(5 * time.Second))
	line := `{"action":"snapshot"}`
	if len(os.Args) > 2 {
		line = os.Args[2]
	}
	if _, err = fmt.Fprintln(conn, line); err != nil {
		return err
	}
	_, err = io.Copy(os.Stdout, conn)
	return err
}

func main() {
	if os.Getuid() != 0 {
		log.Fatal("Magisk service required")
	}
	if len(os.Args) >= 2 && os.Args[1] == "ctl" {
		if err := ctl(); err != nil {
			log.Fatal(err)
		}
		return
	}
	if len(os.Args) != 3 {
		log.Fatal("expected package UID and audio APK path")
	}
	uid, err := strconv.ParseUint(os.Args[1], 10, 32)
	if err != nil || uid < 10000 || uid > 19999 {
		log.Fatal("invalid system app UID")
	}
	syscall.Umask(0077)
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: socket, Net: "unix"})
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()
	if err = os.MkdirAll(dataDir, 0700); err != nil {
		log.Fatal(err)
	}
	configureLocaleStorage(filepath.Join(dataDir, "locale"))
	if err = creds.InitMagiskVault(dataDir); err != nil {
		log.Fatal(err)
	}
	a := &audio{apk: os.Args[2], source: capture.NewExternalSource("Android AudioPolicy", 48000), changed: make(chan struct{}, 1)}
	ctrl, err := api.NewController(api.Options{
		DataDir: dataDir, SenderName: detectSenderName(), Locale: effectiveLocale(), ExternalAudio: a.source,
		ExclusivePlayback: true, AutoConnectWindow: 2 * time.Minute, OnChange: a.onChange,
	})
	if err != nil {
		log.Fatal(err)
	}
	if err = ctrl.Start(); err != nil {
		log.Fatal(err)
	}
	defer ctrl.Stop()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	done := make(chan struct{})
	go func() { defer close(done); a.run(ctx, ctrl) }()
	go func() {
		<-ctx.Done()
		a.markShutdown()
		listener.Close()
	}()
	slots := make(chan struct{}, 4)
	for {
		conn, err := listener.AcceptUnix()
		if err != nil {
			break
		}
		if !allowed(conn, uint32(uid)) {
			conn.Close()
			continue
		}
		select {
		case slots <- struct{}{}:
			go func() { defer func() { <-slots }(); serve(conn, ctrl, a) }()
		default:
			conn.Close()
		}
	}
	a.markShutdown()
	disconnectAndWait(ctrl, shutdownWaitTimeout, teardownFlushWait)
	stop()
	<-done
}
