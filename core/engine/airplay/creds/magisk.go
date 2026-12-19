//go:build lumapod_magisk && !windows && !darwin

// SPDX-License-Identifier: GPL-3.0-only
package creds

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// The module runs before the TV UI is opened. Keep its key separate from
// exported app data, in the root-only, non-backed-up Magisk state directory.
var vault cipher.AEAD

// InitMagiskVault runs once, under the daemon's single-instance lock.
func InitMagiskVault(dir string) error {
	path := filepath.Join(dir, "vault.key")
	key, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		if _, stat := os.Stat(filepath.Join(dir, "credentials.dat")); !errors.Is(stat, os.ErrNotExist) {
			return errKeyUnavailable
		}
		key = make([]byte, 32)
		if _, err = rand.Read(key); err != nil {
			return err
		}
		if err = writeFileSynced(path+".tmp", key); err != nil {
			return err
		}
		if err = os.Rename(path+".tmp", path); err != nil {
			return err
		}
	} else if err != nil {
		return err
	}
	if len(key) != 32 {
		return errKeyUnavailable
	}
	block, err := aes.NewCipher(key)
	clear(key)
	if err != nil {
		return err
	}
	vault, err = cipher.NewGCMWithRandomNonce(block)
	return err
}

func protect(plain []byte) ([]byte, error) {
	if vault == nil {
		return nil, errKeyUnavailable
	}
	return vault.Seal(nil, nil, plain, nil), nil
}

func unprotect(blob []byte) ([]byte, error) {
	if vault == nil {
		return nil, errKeyUnavailable
	}
	plain, err := vault.Open(nil, nil, blob, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: cannot authenticate vault", errKeyUnavailable)
	}
	return plain, nil
}
