package email

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNormalizeEmail(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"  User@Example.COM  ", "user@example.com"},
		{"user+tag@gmail.com", "user@gmail.com"},
		{"user+tag@GMAIL.COM", "user@gmail.com"},
		{"user+tag@googlemail.com", "user@googlemail.com"},
		{"user+tag@outlook.com", "user@outlook.com"},
		{"user+tag@hotmail.com", "user@hotmail.com"},
		{"user+tag@live.com", "user@live.com"},
		{"user+tag@yahoo.com", "user@yahoo.com"},
		{"user+tag@ymail.com", "user@ymail.com"},
		{"user+tag@icloud.com", "user@icloud.com"},
		{"user+tag@me.com", "user@me.com"},
		{"user+tag@mac.com", "user@mac.com"},
		{"user+tag@protonmail.com", "user@protonmail.com"},
		{"user+tag@proton.me", "user@proton.me"},
		{"user+tag@custom.com", "user+tag@custom.com"}, // unknown provider, keep +tag
		{"USER@EXAMPLE.COM", "user@example.com"},
		{"user@example.com", "user@example.com"},
		{"  spaces  ", "spaces"}, // edge case: no @, just trimmed and lowercased
		{"", ""},                 // empty string
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := NormalizeEmail(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestNormalizeEmail_Idempotent(t *testing.T) {
	// Normalizing an already-normalized email should be idempotent
	emails := []string{
		"user@example.com",
		"user+tag@gmail.com",
		"USER@Example.COM",
		"  User+Tag@Gmail.Com  ",
	}
	for _, email := range emails {
		once := NormalizeEmail(email)
		twice := NormalizeEmail(once)
		assert.Equal(t, once, twice, "normalization should be idempotent for %q", email)
	}
}

func TestNormalizeEmail_DifferentEmails(t *testing.T) {
	// Different emails should produce different normalized forms
	assert.NotEqual(t, NormalizeEmail("user1@example.com"), NormalizeEmail("user2@example.com"))
	assert.NotEqual(t, NormalizeEmail("user@gmail.com"), NormalizeEmail("user@yahoo.com"))
	// Unknown providers keep +tag, so these should differ from the base
	assert.NotEqual(t, NormalizeEmail("user@custom.com"), NormalizeEmail("user+tag@custom.com"))
}
