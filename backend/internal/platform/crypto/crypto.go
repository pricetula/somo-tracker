// Package crypto provides symmetric encryption for sensitive outbox payloads.
//
// OTP delivery payloads (email + code + expiry) are encrypted with a key derived
// from EMAIL_HMAC_KEY using AES-256-GCM before being written to the email_outbox
// table. The plaintext code is never stored in the database.
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// DeriveKey derives a 32-byte encryption key from the HMAC secret using SHA-256.
// The derivation is one-way: the HMAC key cannot be recovered from the output.
func DeriveKey(hmacKey string) []byte {
	sum := sha256.Sum256([]byte(hmacKey))
	return sum[:]
}

// otpPayload is the plaintext structure encrypted in the email outbox.
// ExpiresAt allows the worker (or an auditor) to confirm the code is still valid.
type otpPayload struct {
	Email     string    `json:"email"`
	Code      string    `json:"code"`
	ExpiresAt time.Time `json:"expires_at"`
}

// EncryptOTPPayload encrypts an OTP delivery payload (email + code + expiry).
// The returned ciphertext is prefixed with a random nonce and authenticated
// with AES-256-GCM. Only ciphertext is ever persisted to email_outbox.
func EncryptOTPPayload(email, code string, expiresAt time.Time, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("create cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create gcm: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("generate nonce: %w", err)
	}

	plaintext, err := json.Marshal(otpPayload{
		Email:     email,
		Code:      code,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return nil, fmt.Errorf("marshal payload: %w", err)
	}

	return gcm.Seal(nonce, nonce, plaintext, nil), nil
}

// DecryptOTPPayload decrypts an OTP delivery payload and returns email, code, expiry.
func DecryptOTPPayload(ciphertext []byte, key []byte) (email, code string, expiresAt time.Time, err error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", "", time.Time{}, fmt.Errorf("create cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", "", time.Time{}, fmt.Errorf("create gcm: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return "", "", time.Time{}, errors.New("ciphertext too short")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", "", time.Time{}, fmt.Errorf("decrypt: %w", err)
	}

	var payload otpPayload
	if err := json.Unmarshal(plaintext, &payload); err != nil {
		return "", "", time.Time{}, fmt.Errorf("unmarshal payload: %w", err)
	}

	return payload.Email, payload.Code, payload.ExpiresAt, nil
}
