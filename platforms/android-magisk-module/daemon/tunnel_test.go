// SPDX-License-Identifier: GPL-3.0-only
package main

import "testing"

func TestApplyAndRestoreLoopbackPropOverrides(t *testing.T) {
	store := map[string]string{
		"media.nuplayer.tunneling":       "",
		"media.nuplayer.offload.disable": "false",
	}
	ops := propOps{
		get: func(key string) (string, error) {
			return store[key], nil
		},
		set: func(key, value string) error {
			store[key] = value
			return nil
		},
	}

	restore := applyLoopbackPropOverrides(ops)
	if store["media.nuplayer.tunneling"] != "false" {
		t.Fatalf("expected tunneling=false, got %q", store["media.nuplayer.tunneling"])
	}
	if store["media.nuplayer.offload.disable"] != "true" {
		t.Fatalf("expected offload.disable=true, got %q", store["media.nuplayer.offload.disable"])
	}

	restore()
	if store["media.nuplayer.tunneling"] != "" {
		t.Fatalf("expected tunneling restored to empty, got %q", store["media.nuplayer.tunneling"])
	}
	if store["media.nuplayer.offload.disable"] != "false" {
		t.Fatalf("expected offload.disable restored to false, got %q", store["media.nuplayer.offload.disable"])
	}
}
