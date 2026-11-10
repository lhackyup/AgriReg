package handlers

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

const encryptedPrefix = "enc:v1:"

// getEncryptionKey derives a 32-byte AES-256 key from SMTP_ENCRYPTION_KEY or falls back to JWT_SECRET.
func getEncryptionKey() ([]byte, error) {
	keyStr := strings.TrimSpace(os.Getenv("SMTP_ENCRYPTION_KEY"))
	if keyStr == "" {
		keyStr = strings.TrimSpace(os.Getenv("JWT_SECRET"))
	}
	if keyStr == "" {
		// In dev/test when neither is set, use the runtime jwtKey if available
		jwtKeyMu.RLock()
		defer jwtKeyMu.RUnlock()
		if len(jwtKey) > 0 {
			hash := sha256.Sum256(jwtKey)
			return hash[:], nil
		}
		return nil, errors.New("no encryption key configured (SMTP_ENCRYPTION_KEY or JWT_SECRET required)")
	}

	hash := sha256.Sum256([]byte(keyStr))
	return hash[:], nil
}

// EncryptSecret encrypts plaintext using AES-256-GCM.
// Returns a prefixed base64 string "enc:v1:<base64-ciphertext-with-nonce>".
// If plaintext is empty, it returns empty string without error.
func EncryptSecret(plaintext string) (string, error) {
	if plaintext == "" {
		return "", nil
	}

	key, err := getEncryptionKey()
	if err != nil {
		return "", fmt.Errorf("failed to get encryption key: %w", err)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create gcm: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("failed to generate nonce: %w", err)
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return encryptedPrefix + base64.StdEncoding.EncodeToString(ciphertext), nil
}

// DecryptSecret decrypts an AES-256-GCM encrypted string with "enc:v1:" prefix.
// If the string does not have the prefix, it is treated as legacy unencrypted plaintext.
func DecryptSecret(encryptedText string) (string, error) {
	if encryptedText == "" {
		return "", nil
	}

	// Backward compatibility: if not prefixed, return as-is (unencrypted legacy value)
	if !strings.HasPrefix(encryptedText, encryptedPrefix) {
		return encryptedText, nil
	}

	rawCiphertext := strings.TrimPrefix(encryptedText, encryptedPrefix)
	data, err := base64.StdEncoding.DecodeString(rawCiphertext)
	if err != nil {
		return "", fmt.Errorf("failed to decode base64 ciphertext: %w", err)
	}

	key, err := getEncryptionKey()
	if err != nil {
		return "", fmt.Errorf("failed to get encryption key: %w", err)
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("failed to create gcm: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("ciphertext too short")
	}

	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("failed to decrypt ciphertext: %w", err)
	}

	return string(plaintext), nil
}
