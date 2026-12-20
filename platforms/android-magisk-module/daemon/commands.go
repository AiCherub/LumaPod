// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"strings"

	"lumapod/core/api"
	"lumapod/core/engine/discovery"
)

const maxImportedImageBytes = 10 * 1024 * 1024

type bonjourItem struct {
	Name    string   `json:"name"`
	Service string   `json:"service"`
	Host    string   `json:"host"`
	Port    int      `json:"port"`
	TXT     []string `json:"txt,omitempty"`
}

type daemonCommand struct {
	api.Command
	Artist    string        `json:"artist,omitempty"`
	Album     string        `json:"album,omitempty"`
	Source    string        `json:"source,omitempty"`
	ImageData []byte        `json:"imageData,omitempty"`
	ImageMIME string        `json:"imageMime,omitempty"`
	Records   []bonjourItem `json:"records,omitempty"`
	MaxLines  int           `json:"maxLines,omitempty"`
}

// IPC deliberately exposes a safe subset of the desktop controller. In particular
// no arbitrary file paths, executables or capture endpoints cross this boundary.
func handle(c *api.Controller, request []byte) error {
	_, err := handleCommand(c, request)
	return err
}

func handleCommand(c *api.Controller, request []byte) (string, error) {
	cat := dcat()
	var cmd daemonCommand
	if err := json.Unmarshal(request, &cmd); err != nil {
		return "", errors.New(cat.invalidRequest)
	}
	switch cmd.Action {
	case "snapshot":
		return "", nil
	case "setLocale":
		loc := setDaemonLocale(cmd.Text)
		c.SetLocale(loc)
		return "", nil
	case "connect", "removeManual":
		s := c.Snapshot()
		for _, d := range s.Devices {
			if d.ID != cmd.ID {
				continue
			}
			if cmd.Action == "removeManual" {
				if !d.Manual || d.ID == s.ActiveDeviceID {
					return "", errors.New(cat.disconnectFirst)
				}
				return "", c.RemoveManualDevice(d.ID)
			}
			if s.Busy || s.Pairing != nil {
				return "", errors.New(cat.disconnectCurrentFirst)
			}
			return "", c.Connect(d.ID)
		}
		return "", errors.New(cat.deviceNotFound)
	case "addManual":
		host := strings.TrimSpace(cmd.Host)
		if ip := net.ParseIP(host); ip != nil {
			ip4 := ip.To4()
			if ip4 == nil || ip4.IsLoopback() || (!ip4.IsGlobalUnicast() && !ip4.IsLinkLocalUnicast()) {
				return "", errors.New(cat.invalidIPv4)
			}
			host = ip4.String()
		} else {
			lower := strings.ToLower(host)
			if host == "" || lower == "localhost" || strings.Contains(host, "://") || strings.ContainsAny(host, "/ \t\r\n") {
				return "", errors.New(cat.invalidHostOrIP)
			}
		}
		if cmd.Port == 0 {
			cmd.Port = 7000
		}
		return "", c.AddManualDevice(host, cmd.Name, cmd.Port, cmd.Password)
	case "password", "pin":
		s := c.Snapshot()
		if s.Pairing == nil || s.Pairing.Kind != cmd.Action {
			return "", errors.New(cat.pairingExpired)
		}
		if cmd.Action == "pin" {
			c.SubmitPIN(cmd.Text)
		} else {
			secret := cmd.Password
			if secret == "" {
				secret = cmd.Text
			}
			c.SubmitPassword(s.Pairing.DeviceID, s.Pairing.TargetID, secret)
		}
		return "", nil
	case "importImageBytes":
		if len(cmd.ImageData) == 0 {
			return "", errors.New(cat.emptyImage)
		}
		if len(cmd.ImageData) > maxImportedImageBytes {
			return "", errors.New(cat.imageTooLarge)
		}
		return "", c.ImportCustomImageBytes(cmd.Name, cmd.ImageData)
	case "mediaTrack":
		if len(cmd.ImageData) > maxImportedImageBytes {
			return "", errors.New(cat.coverTooLarge)
		}
		c.UpdateMediaTrack(cmd.Text, cmd.Artist, cmd.Album, cmd.Source, cmd.ImageData, cmd.ImageMIME)
		return "", nil
	case "clearMedia":
		c.ClearMediaTrack()
		return "", nil
	case "observeBonjour":
		records := make([]discovery.BonjourRecord, 0, len(cmd.Records))
		for _, item := range cmd.Records {
			records = append(records, discovery.BonjourRecord{
				Name:    item.Name,
				Service: item.Service,
				Host:    item.Host,
				Port:    item.Port,
				TXT:     item.TXT,
			})
		}
		c.ObserveExternalDevices(records)
		return "", nil
	case "readLogs":
		lines := cmd.MaxLines
		if lines <= 0 || lines > 400 {
			lines = 140
		}
		return tailLogFile(c.LogPath(), lines)
	case "resume":
		c.Resumed()
		return "", nil
	case "shutdown":
		disconnectAndWait(c, shutdownWaitTimeout, teardownFlushWait)
		return "", nil
	case "refresh", "disconnect", "cancelPairing", "volume", "autoConnectLast", "stutterNotify", "preset", "customColors", "customColorAt", "lightMode", "setLatency":
		return "", c.ExecuteJSON(string(request))
	default:
		return "", errors.New(cat.unsupportedAction)
	}
}

func tailLogFile(path string, maxLines int) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", nil
		}
		return "", err
	}
	defer f.Close()

	const maxBytes = 64 * 1024
	if info, err := f.Stat(); err == nil && info.Size() > maxBytes {
		_, _ = f.Seek(info.Size()-maxBytes, io.SeekStart)
	}
	data, err := io.ReadAll(io.LimitReader(f, maxBytes))
	if err != nil {
		return "", err
	}
	data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
	if len(lines) > maxLines {
		lines = lines[len(lines)-maxLines:]
	}
	return strings.Join(lines, "\n"), nil
}
