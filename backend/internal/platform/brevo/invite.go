package brevo

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/metrics"
)

// InviteEmailSender sends school invite emails.
type InviteEmailSender interface {
	// SendInvite sends an invite email with a magic accept link.
	SendInvite(ctx context.Context, email, token, inviterEmail, acceptURL string) error
}

// SendInvite sends an invite email via Brevo with a magic accept link.
// The acceptURL should be the frontend route for accepting invites
// (e.g. https://app.example.com/accept-invite). The token is appended
// as a query parameter.
func (s *Sender) SendInvite(ctx context.Context, email, token, inviterEmail, acceptURL string) error {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	start := time.Now()
	result := "sent"
	defer func() {
		duration := time.Since(start).Seconds()
		metrics.RecordBrevoSend(result)
		metrics.RecordBrevoSendDuration(result, duration)
	}()

	acceptLink := acceptURL + "?token=" + token

	payload := map[string]any{
		"sender": map[string]string{
			"name":  s.senderName,
			"email": s.senderEmail,
		},
		"to": []map[string]string{
			{
				"email": email,
				"name":  email,
			},
		},
		"subject": fmt.Sprintf("You've been invited to join a school on Somotracker by %s", inviterEmail),
		"htmlContent": fmt.Sprintf(
			`<p>You've been invited by <strong>%s</strong> to join a school on Somotracker.</p>
<p>Click the link below to accept the invite and join the school:</p>
<p><a href="%s">Accept Invite</a></p>
<p>This invite expires in 7 days. If you didn't expect this invite, you can safely ignore this email.</p>`,
			inviterEmail, acceptLink,
		),
		"textContent": fmt.Sprintf(
			"You've been invited by %s to join a school on Somotracker.\n\nAccept the invite: %s?token=%s\n\nThis invite expires in 7 days. If you didn't expect this invite, you can safely ignore this email.",
			inviterEmail, acceptURL, token,
		),
	}

	body, err := json.Marshal(payload)
	if err != nil {
		result = "failed"
		return apperr.Wrap(apperr.INTERNAL_ERROR, "marshal invite email payload", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.brevo.com/v3/smtp/email", bytes.NewReader(body))
	if err != nil {
		result = "failed"
		return apperr.Wrap(apperr.INTERNAL_ERROR, "create invite email request", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("api-key", s.apiKey)

	resp, err := s.client.Do(req)
	if err != nil {
		result = "failed"
		return apperr.Wrap(apperr.INTERNAL_ERROR, "send invite email request", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		result = "failed"
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxErrorResponseBytes+1))
		return apperr.New(apperr.INTERNAL_ERROR, fmt.Sprintf("brevo API returned status %d", resp.StatusCode))
	}

	return nil
}
