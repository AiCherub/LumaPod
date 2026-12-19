//go:build lumapod_android_app && !windows && !darwin

// SPDX-License-Identifier: GPL-3.0-only
package creds

import (
	"crypto/aes"
	"crypto/cipher"
	"fmt"
	"sync"
)

// The non-root Android app protects its 32-byte master key with Android KeyStore
// and passes the unwrapped key over a private stdin pipe at engine startup.
var (
	appVaultMu sync.RWMutex
	appVault   cipher.AEAD
)

// InitAppVaultKey configures the in-memory AES-256-GCM vault from a 32-byte key.
func InitAppVaultKey(key []byte) error {
	if len(key) != 32 {
		return errKeyUnavailable
	}
	copyKey := append([]byte(nil), key...)
	block, err := aes.NewCipher(copyKey)
	clear(copyKey)
	if err != nil {
		return err
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return err
	}
	appVaultMu.Lock()
	appVault = aead
	appVaultMu.Unlock()
	return nil
}

func protect(plain []byte) ([]byte, error) {
	appVaultMu.RLock()
	v := appVault
	appVaultMu.RUnlock()
	if v == nil {
		return nil, errKeyUnavailable
	}
	return v.Seal(nil, nil, plain, nil), nil
}

func unprotect(blob []byte) ([]byte, error) {
	appVaultMu.RLock()
	v := appVault
	appVaultMu.RUnlock()
	if v == nil {
		return nil, errKeyUnavailable
	}
	plain, err := v.Open(nil, nil, blob, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: cannot authenticate app vault", errKeyUnavailable)
	}
	return plain, nil
}
