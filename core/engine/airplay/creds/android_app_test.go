//go:build lumapod_android_app && !windows && !darwin

// SPDX-License-Identifier: GPL-3.0-only
package creds

import (
	"bytes"
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestAppVault(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "credentials.dat")
	s := NewStoreAt(path)

	if err := InitAppVaultKey([]byte("short")); !errors.Is(err, errKeyUnavailable) {
		t.Fatalf("expected errKeyUnavailable for short key, got %v", err)
	}

	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	if err := InitAppVaultKey(key); err != nil {
		t.Fatal(err)
	}

	const password = "airplay-secret-value"
	if err := s.SavePassword("homepod-1", password); err != nil {
		t.Fatal(err)
	}
	blob, err := os.ReadFile(path)
	if err != nil || bytes.Contains(blob, []byte(password)) {
		t.Fatal("credentials file missing or stored in plaintext")
	}

	if got := NewStoreAt(path).LoadPassword("homepod-1"); got != password {
		t.Fatalf("restored password mismatch: got %q", got)
	}

	blob[len(blob)-1] ^= 1
	if _, err := unprotect(blob); !errors.Is(err, errKeyUnavailable) {
		t.Fatalf("expected errKeyUnavailable for tampered blob, got %v", err)
	}
}
