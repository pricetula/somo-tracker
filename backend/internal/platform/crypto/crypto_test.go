package crypto

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEncryptDecryptRoundtrip(t *testing.T) {
	key := DeriveKey("test-hmac-key-32-bytes-long!!")
	require.Len(t, key, 32, "derived key must be 32 bytes")

	expiresAt := time.Now().Add(10 * time.Minute)
	ciphertext, err := EncryptOTPPayload("user@example.com", "123456", expiresAt, key)
	require.NoError(t, err)

	// Ciphertext must include a nonce plus authenticated plaintext; it must not
	// be the raw plaintext code.
	require.Greater(t, len(ciphertext), 16, "encrypted payload must be larger than the plaintext code")
	assert.NotEqual(t, []byte("123456"), ciphertext, "ciphertext must not equal the plaintext code")

	email, code, gotExpiresAt, err := DecryptOTPPayload(ciphertext, key)
	require.NoError(t, err)
	assert.Equal(t, "user@example.com", email)
	assert.Equal(t, "123456", code)
	assert.Equal(t, expiresAt.Unix(), gotExpiresAt.Unix())
}

func TestEncryptOTPPayload_DifferentNonceProducesDifferentCiphertext(t *testing.T) {
	key := DeriveKey("test-hmac-key-32-bytes-long!!")

	a, err := EncryptOTPPayload("user@example.com", "123456", time.Now().Add(time.Minute), key)
	require.NoError(t, err)
	b, err := EncryptOTPPayload("user@example.com", "123456", time.Now().Add(time.Minute), key)
	require.NoError(t, err)
	assert.NotEqual(t, a, b, "random nonce must produce different ciphertext each time")
}

func TestDecryptOTPPayload_TamperedCiphertextFails(t *testing.T) {
	key := DeriveKey("test-hmac-key-32-bytes-long!!")

	ciphertext, err := EncryptOTPPayload("user@example.com", "123456", time.Now().Add(time.Minute), key)
	require.NoError(t, err)
	// Flip a byte in the ciphertext (excluding nonce).
	ciphertext[len(ciphertext)-1] ^= 0xff

	_, _, _, err = DecryptOTPPayload(ciphertext, key)
	require.Error(t, err, "tampered ciphertext must fail to decrypt")
}

func TestDecryptOTPPayload_WrongKeyFails(t *testing.T) {
	key := DeriveKey("test-hmac-key-32-bytes-long!!")
	wrongKey := DeriveKey("a-different-key-32-bytes-long!!")

	ciphertext, err := EncryptOTPPayload("user@example.com", "123456", time.Now().Add(time.Minute), key)
	require.NoError(t, err)

	_, _, _, err = DecryptOTPPayload(ciphertext, wrongKey)
	require.Error(t, err, "wrong key must fail to decrypt")
}

func TestDeriveKey_IsDeterministic(t *testing.T) {
	assert.Equal(t, DeriveKey("secret"), DeriveKey("secret"))
	assert.NotEqual(t, DeriveKey("secret"), DeriveKey("different"))
}
