// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"lumapod/core/api"
	"testing"
)

func TestOnlyTVCommands(t *testing.T) {
	dir := t.TempDir()
	controller, err := api.NewController(api.Options{DataDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	for _, request := range []string{
		`{"action":"importImagePath","filePath":"/system/build.prop"}`,
		`{"action":"importImageBytes","name":"empty.png"}`,
		`{"action":"captureEndpoint"}`,
		`{"action":"connect","id":"not-listed"}`,
		`{"action":"addManual","host":"127.0.0.1"}`,
		`{"action":"addManual","host":"localhost"}`,
		`{"action":"pin","text":"1111"}`,
		`{"action":"password","text":"no prompt"}`,
		`{"action":"customColors","colors":["xyz"]}`,
		`{"action":"preset","presetId":"invalid"}`,
		`{"action":"setLatency","latencyMode":"bogus"}`,
		`{"action":"setLatency","latencyMode":"custom","latencyMs":5}`, `{`,
	} {
		if handle(controller, []byte(request)) == nil {
			t.Errorf("accepted %q", request)
		}
	}
	for _, request := range []string{
		`{"action":"autoConnectLast","enabled":false}`,
		`{"action":"preset","presetId":"tide"}`,
		`{"action":"customColorAt","index":0,"text":"#FF00AA"}`,
		`{"action":"mediaTrack","text":"Song","artist":"Artist"}`,
		`{"action":"clearMedia"}`,
		`{"action":"observeBonjour","records":[]}`,
		`{"action":"readLogs","maxLines":50}`,
		`{"action":"setLocale","text":"ko"}`,
		`{"action":"setLocale","text":""}`,
		`{"action":"resume"}`,
		`{"action":"lightMode","mode":"off"}`,
		`{"action":"setLatency","latencyMode":"balanced"}`,
		`{"action":"stutterNotify","enabled":false}`,
		`{"action":"shutdown"}`,
	} {
		if err := handle(controller, []byte(request)); err != nil {
			t.Fatal(err)
		}
	}
	again, err := api.NewController(api.Options{DataDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	snap := again.Snapshot()
	if snap.AutoConnectLast || snap.StutterNotify || snap.PresetID != "tide" || snap.LightMode != api.LightModeOff ||
		snap.LatencyMode != api.LatencyBalanced || snap.LatencyMS != api.LatencyBalancedMS {
		t.Fatalf("settings not restored: %+v", snap)
	}
}
