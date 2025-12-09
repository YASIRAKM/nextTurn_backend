package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"os"
)

// DecryptPayload expects a base64-encoded value which is: iv || ciphertext
// The AES key is derived from the environment variable PAYLOAD_SECRET (any length).
// It returns the decrypted plaintext string.
func DecryptPayload(encoded string) (string, error) {
	if encoded == "" {
		return "", errors.New("empty payload")
	}

	// Read secret from env
	secret := os.Getenv("PAYLOAD_SECRET")
	if secret == "" {
		return "", errors.New("PAYLOAD_SECRET not set in env")
	}

	// Derive 32 byte key using SHA-256 (safe and deterministic)
	key := deriveKey(secret)

	// Decode base64
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}

	// Must be at least one block for IV
	if len(data) < aes.BlockSize {
		return "", errors.New("ciphertext too short")
	}

	iv := data[:aes.BlockSize]
	ciphertext := data[aes.BlockSize:]

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	// Use CFB mode for streaming decryption (same used in examples)
	stream := cipher.NewCFBDecrypter(block, iv)
	stream.XORKeyStream(ciphertext, ciphertext)

	return string(ciphertext), nil
}

// EncryptPayload is provided for convenience (useful for testing).
// It returns base64(iv + ciphertext).
func EncryptPayload(plaintext string) (string, error) {
	secret := os.Getenv("PAYLOAD_SECRET")
	if secret == "" {
		return "", errors.New("PAYLOAD_SECRET not set in env")
	}
	key := deriveKey(secret)

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	// Generate a random IV
	iv := make([]byte, aes.BlockSize)
	_, err = randRead(iv)
	if err != nil {
		return "", err
	}

	plaintextBytes := []byte(plaintext)
	stream := cipher.NewCFBEncrypter(block, iv)
	stream.XORKeyStream(plaintextBytes, plaintextBytes)

	combined := append(iv, plaintextBytes...)
	return base64.StdEncoding.EncodeToString(combined), nil
}

// deriveKey returns a 32-byte key derived from secret using SHA-256
func deriveKey(secret string) []byte {
	h := sha256.Sum256([]byte(secret))
	return h[:] // 32 bytes
}
// randRead is a tiny wrapper so we can mock in tests if needed
func randRead(b []byte) (int, error) {
	// Use crypto/rand to fill IV
	return rand.Read(b)
}

