//go:build linux && lumapod_android_app

// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"sync/atomic"

	"golang.org/x/sys/unix"
	"lumapod/core/engine/capture"
)

type pcmServer struct {
	name         string
	listener     *net.UnixListener
	source       *capture.ExternalSource
	uid          uint32
	frames       atomic.Uint64
	signalFrames atomic.Uint64
}

func startPCMServer(source *capture.ExternalSource) (*pcmServer, error) {
	var nonce [8]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return nil, err
	}
	name := fmt.Sprintf("lumapod.app.%d.%s.pcm", os.Getpid(), hex.EncodeToString(nonce[:]))
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: "@" + name, Net: "unix"})
	if err != nil {
		return nil, err
	}
	s := &pcmServer{
		name:     name,
		listener: listener,
		source:   source,
		uid:      uint32(os.Getuid()),
	}
	go s.acceptLoop()
	return s, nil
}

func (s *pcmServer) Close() {
	if s.listener != nil {
		_ = s.listener.Close()
	}
}

func (s *pcmServer) allowed(conn *net.UnixConn) bool {
	rawConn, err := conn.SyscallConn()
	if err != nil {
		return false
	}
	var cred *unix.Ucred
	err = rawConn.Control(func(fd uintptr) {
		cred, _ = unix.GetsockoptUcred(int(fd), unix.SOL_SOCKET, unix.SO_PEERCRED)
	})
	return err == nil && cred != nil && cred.Uid == s.uid
}

func (s *pcmServer) acceptLoop() {
	for {
		conn, err := s.listener.AcceptUnix()
		if err != nil {
			return
		}
		if !s.allowed(conn) {
			log.Printf("pcm: rejected unauthorized peer")
			_ = conn.Close()
			continue
		}
		s.serveConn(conn)
	}
}

func (s *pcmServer) serveConn(conn *net.UnixConn) {
	defer conn.Close()
	buf := make([]byte, 1920*4) // up to 40ms of 48kHz stereo PCM16
	var carry [4]byte
	carryLen := 0
	var sampleBuf []int16

	for {
		if carryLen > 0 {
			copy(buf[:carryLen], carry[:carryLen])
		}
		n, err := conn.Read(buf[carryLen:])
		if n > 0 {
			total := carryLen + n
			aligned := total &^ 3
			carryLen = total - aligned
			if carryLen > 0 {
				copy(carry[:carryLen], buf[aligned:total])
			}
			if aligned >= 4 {
				var hasSignal bool
				sampleBuf, hasSignal = decodePCMLE(buf[:aligned], sampleBuf)
				if len(sampleBuf) > 0 {
					s.source.PushPCM(sampleBuf, 48000)
					f := uint64(len(sampleBuf) / 2)
					s.frames.Add(f)
					if hasSignal {
						s.signalFrames.Add(f)
					}
				}
			}
		}
		if err != nil {
			if err != io.EOF {
				log.Printf("pcm: stream ended: %v", err)
			}
			return
		}
	}
}
