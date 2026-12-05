// Package email provides email normalization utilities.
// All email normalization across the codebase should use the functions in this
// package to ensure consistent handling of email addresses for validation,
// database identity, rate limits, returning-user markers, and logging-safe hashes.
package email

import (
	"strings"
)

// NormalizeEmail is the canonical email normalization function.
// It performs the following steps:
//  1. Trim whitespace
//  2. Lowercase
//  3. Strip +tag aliases for known safe providers (Gmail, Outlook, Yahoo, iCloud, Proton)
//
// All consumers (auth service, rate limiter, validator, etc.) must use this
// function to ensure equivalent mailbox inputs produce identical normalized forms.
func NormalizeEmail(email string) string {
	email = strings.TrimSpace(email)
	email = strings.ToLower(email)

	// Strip +tag for known providers
	atIdx := strings.Index(email, "@")
	if atIdx > 0 {
		localPart := email[:atIdx]
		domain := email[atIdx+1:]

		// Check if provider supports +tag and strip it
		if isSafePlusTagProvider(domain) {
			if plusIdx := strings.Index(localPart, "+"); plusIdx >= 0 {
				localPart = localPart[:plusIdx]
			}
		}
		email = localPart + "@" + domain
	}

	return email
}

// isSafePlusTagProvider returns true for providers known to support +tag addressing.
func isSafePlusTagProvider(domain string) bool {
	safeProviders := map[string]bool{
		"gmail.com":      true,
		"googlemail.com": true,
		"outlook.com":    true,
		"hotmail.com":    true,
		"live.com":       true,
		"yahoo.com":      true,
		"ymail.com":      true,
		"icloud.com":     true,
		"me.com":         true,
		"mac.com":        true,
		"protonmail.com": true,
		"proton.me":      true,
	}
	return safeProviders[domain]
}
