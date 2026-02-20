// Package sync provides encryption and decryption for .env files.
package sync

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"os"

	"golang.org/x/crypto/scrypt"
)

const (
	saltSize = 32
	keySize  = 32
)

// DeriveKey derives an AES-256 key from a password using scrypt.
func DeriveKey(password string, salt []byte) ([]byte, error) {
	key, err := scrypt.Key([]byte(password), salt, 32768, 8, 1, keySize)
	if err != nil {
		return nil, fmt.Errorf("deriving key: %w", err)
	}
	return key, nil
}

// Encrypt encrypts data using AES-256-GCM with a password-derived key.
func Encrypt(plaintext []byte, password string) ([]byte, error) {
	salt := make([]byte, saltSize)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil, fmt.Errorf("generating salt: %w", err)
	}

	key, err := DeriveKey(password, salt)
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("creating cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("creating GCM: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("generating nonce: %w", err)
	}

	ciphertext := gcm.Seal(nil, nonce, plaintext, nil)

	// Format: salt + nonce + ciphertext, base64 encoded
	result := make([]byte, 0, saltSize+len(nonce)+len(ciphertext))
	result = append(result, salt...)
	result = append(result, nonce...)
	result = append(result, ciphertext...)

	encoded := base64.StdEncoding.EncodeToString(result)
	return []byte(encoded), nil
}

// Decrypt decrypts data encrypted with Encrypt.
func Decrypt(encoded []byte, password string) ([]byte, error) {
	data, err := base64.StdEncoding.DecodeString(string(encoded))
	if err != nil {
		return nil, fmt.Errorf("decoding base64: %w", err)
	}

	if len(data) < saltSize+12 {
		return nil, fmt.Errorf("encrypted data too short")
	}

	salt := data[:saltSize]
	key, err := DeriveKey(password, salt)
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("creating cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("creating GCM: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(data) < saltSize+nonceSize {
		return nil, fmt.Errorf("encrypted data too short for nonce")
	}

	nonce := data[saltSize : saltSize+nonceSize]
	ciphertext := data[saltSize+nonceSize:]

	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("decrypting: %w", err)
	}

	return plaintext, nil
}

// EncryptFile encrypts a file and writes the result to outPath.
func EncryptFile(inPath, outPath, password string) error {
	data, err := os.ReadFile(inPath)
	if err != nil {
		return fmt.Errorf("reading file: %w", err)
	}

	encrypted, err := Encrypt(data, password)
	if err != nil {
		return err
	}

	if err := os.WriteFile(outPath, encrypted, 0644); err != nil {
		return fmt.Errorf("writing encrypted file: %w", err)
	}

	return nil
}

// DecryptFile decrypts a file and writes the result to outPath.
func DecryptFile(inPath, outPath, password string) error {
	data, err := os.ReadFile(inPath)
	if err != nil {
		return fmt.Errorf("reading encrypted file: %w", err)
	}

	decrypted, err := Decrypt(data, password)
	if err != nil {
		return err
	}

	if err := os.WriteFile(outPath, decrypted, 0644); err != nil {
		return fmt.Errorf("writing decrypted file: %w", err)
	}

	return nil
}
