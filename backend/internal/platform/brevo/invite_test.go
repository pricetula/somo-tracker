package brevo

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type inviteRoundTripFunc func(*http.Request) (*http.Response, error)

func (f inviteRoundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestSender_SendInvite_Success(t *testing.T) {
	var capturedBody map[string]any
	sender := New("api-key", "sender@example.com", "SomoTracker")
	sender.client = &http.Client{
		Transport: inviteRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			assert.Equal(t, "POST", req.Method)
			assert.Equal(t, "https://api.brevo.com/v3/smtp/email", req.URL.String())
			assert.Equal(t, "api-key", req.Header.Get("api-key"))
			assert.Equal(t, "application/json", req.Header.Get("Content-Type"))

			body, err := io.ReadAll(req.Body)
			require.NoError(t, err)
			require.NoError(t, json.Unmarshal(body, &capturedBody))

			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(`{"messageId":"msg-123"}`)),
				Header:     make(http.Header),
			}, nil
		}),
	}

	err := sender.SendInvite(context.Background(), "invitee@example.com", "invite-token-abc", "inviter@example.com", "https://app.example.com/accept-invite")
	require.NoError(t, err)

	assert.Equal(t, "invitee@example.com", capturedBody["to"].([]any)[0].(map[string]any)["email"])
	assert.Equal(t, "SomoTracker", capturedBody["sender"].(map[string]any)["name"])
	assert.Equal(t, "sender@example.com", capturedBody["sender"].(map[string]any)["email"])
	assert.Contains(t, capturedBody["subject"].(string), "invited")
	assert.Contains(t, capturedBody["subject"].(string), "inviter@example.com")
	assert.Contains(t, capturedBody["htmlContent"].(string), "invite-token-abc")
	assert.Contains(t, capturedBody["htmlContent"].(string), "https://app.example.com/accept-invite?token=invite-token-abc")
	assert.Contains(t, capturedBody["textContent"].(string), "invite-token-abc")
}

func TestSender_SendInvite_BrevoError(t *testing.T) {
	sender := New("api-key", "sender@example.com", "SomoTracker")
	sender.client = &http.Client{
		Transport: inviteRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusInternalServerError,
				Body:       io.NopCloser(strings.NewReader("error")),
				Header:     make(http.Header),
			}, nil
		}),
	}

	err := sender.SendInvite(context.Background(), "invitee@example.com", "token", "inviter@example.com", "https://app.example.com/accept-invite")
	require.Error(t, err)
}

func TestSender_SendInvite_RequestError(t *testing.T) {
	sender := New("api-key", "sender@example.com", "SomoTracker")
	sender.client = &http.Client{
		Transport: inviteRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			return nil, context.DeadlineExceeded
		}),
	}

	err := sender.SendInvite(context.Background(), "invitee@example.com", "token", "inviter@example.com", "https://app.example.com/accept-invite")
	require.Error(t, err)
}
