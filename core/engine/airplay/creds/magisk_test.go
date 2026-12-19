//go:build lumapod_magisk && !windows && !darwin

// SPDX-License-Identifier: GPL-3.0-only
package creds

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestMagiskVault(t *testing.T) {
	dir := t.TempDir()
	if err := InitMagiskVault(dir); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "credentials.dat")
	s := NewStoreAt(path)
	const password = "test-only-secret"
	if err := s.SavePassword("test", password); err != nil {
		t.Fatal(err)
	}
	blob, err := os.ReadFile(path)
	if err != nil || bytes.Contains(blob, []byte(password)) {
		t.Fatal("plaintext or unavailable ciphertext")
	}
	if err := InitMagiskVault(dir); err != nil {
		t.Fatal(err)
	}
	if NewStoreAt(path).LoadPassword("test") != password {
		t.Fatal("cannot restore credential")
	}
	blob[len(blob)-1] ^= 1
	if _, err := unprotect(blob); err == nil {
		t.Fatal("accepted tampered ciphertext")
	}
	if err := os.Remove(filepath.Join(dir, "vault.key")); err != nil {
		t.Fatal(err)
	}
	if err := InitMagiskVault(dir); !errors.Is(err, errKeyUnavailable) {
		t.Fatal("replaced a lost key")
	}
}
