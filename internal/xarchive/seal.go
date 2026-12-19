package xarchive

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"

	"golang.org/x/crypto/scrypt"
)

// A sealed blob: sealMagic, a 16-byte salt, a 12-byte nonce, then the
// AES-256-GCM ciphertext of the plaintext. The key is scrypt(password, salt)
// with the parameters below (the 2017 interactive recommendation, 128 MiB):
// guessing a password costs as much as the password allows, and a wrong one
// fails the GCM tag rather than giving garbage.
var sealMagic = []byte("XOLLAMA-SEALED-1\n")

const (
	scryptN   = 1 << 17
	scryptR   = 8
	scryptP   = 1
	saltBytes = 16
)

// ErrWrongPassword is a sealed blob the password does not open.
var ErrWrongPassword = errors.New("wrong password: the secrets could not be unsealed")

func sealKey(password string, salt []byte) ([]byte, error) {
	return scrypt.Key([]byte(password), salt, scryptN, scryptR, scryptP, 32)
}

// Seal encrypts plaintext with password.
func Seal(plaintext []byte, password string) ([]byte, error) {
	if password == "" {
		return nil, errors.New("sealing needs a password")
	}
	salt := make([]byte, saltBytes)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	key, err := sealKey(password, salt)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	out := append(append(append([]byte{}, sealMagic...), salt...), nonce...)
	return gcm.Seal(out, nonce, plaintext, sealMagic), nil
}

// Unseal decrypts what Seal wrote.
func Unseal(sealed []byte, password string) ([]byte, error) {
	if !bytes.HasPrefix(sealed, sealMagic) {
		return nil, errors.New("not a sealed xollama blob")
	}
	rest := sealed[len(sealMagic):]
	if len(rest) < saltBytes+12+16 {
		return nil, errors.New("the sealed secrets are truncated")
	}
	salt := rest[:saltBytes]
	key, err := sealKey(password, salt)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := rest[saltBytes : saltBytes+gcm.NonceSize()]
	plain, err := gcm.Open(nil, nonce, rest[saltBytes+gcm.NonceSize():], sealMagic)
	if err != nil {
		return nil, fmt.Errorf("%w", ErrWrongPassword)
	}
	return plain, nil
}
