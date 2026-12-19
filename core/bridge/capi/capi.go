// SPDX-License-Identifier: GPL-3.0-only
//go:build cgo

// Command capi compiles the shared LumaPod core engine as a C-ABI static
// or shared library (e.g. for macOS Swift via -buildmode=c-archive).
package main

/*
#include <stdlib.h>
*/
import "C"

import (
	"encoding/json"
	"sync"
	"unsafe"

	"lumapod/core/api"
	"lumapod/core/engine/discovery"
)

var (
	mu   sync.RWMutex
	ctrl *api.Controller
)

//export LumaCoreStart
func LumaCoreStart(dataDir, senderName *C.char, exclusivePlayback C.int) *C.char {
	mu.Lock()
	defer mu.Unlock()
	if ctrl != nil {
		return nil
	}
	c, err := api.NewController(api.Options{
		DataDir:           C.GoString(dataDir),
		SenderName:        C.GoString(senderName),
		ExclusivePlayback: exclusivePlayback != 0,
	})
	if err != nil {
		return C.CString(err.Error())
	}
	if err := c.Start(); err != nil {
		return C.CString(err.Error())
	}
	ctrl = c
	return nil
}

//export LumaCoreStop
func LumaCoreStop() {
	mu.Lock()
	c := ctrl
	ctrl = nil
	mu.Unlock()
	if c != nil {
		c.Stop()
	}
}

//export LumaCoreSnapshot
func LumaCoreSnapshot() *C.char {
	mu.RLock()
	c := ctrl
	mu.RUnlock()
	if c == nil {
		return nil
	}
	data, err := json.Marshal(c.Snapshot())
	if err != nil {
		return nil
	}
	return C.CString(string(data))
}

//export LumaCorePresets
func LumaCorePresets() *C.char {
	data, err := json.Marshal(api.Presets())
	if err != nil {
		return nil
	}
	return C.CString(string(data))
}

//export LumaCoreCommand
func LumaCoreCommand(commandJSON *C.char) *C.char {
	mu.RLock()
	c := ctrl
	mu.RUnlock()
	if c == nil {
		return C.CString("引擎未启动")
	}
	if err := c.ExecuteJSON(C.GoString(commandJSON)); err != nil {
		return C.CString(err.Error())
	}
	return nil
}

//export LumaCoreObserveBonjour
func LumaCoreObserveBonjour(recordsJSON *C.char) {
	mu.RLock()
	c := ctrl
	mu.RUnlock()
	if c == nil {
		return
	}
	var records []discovery.BonjourRecord
	if json.Unmarshal([]byte(C.GoString(recordsJSON)), &records) == nil {
		c.ObserveExternalDevices(records)
	}
}

//export LumaCoreFree
func LumaCoreFree(ptr *C.char) {
	C.free(unsafe.Pointer(ptr))
}

func main() {}
