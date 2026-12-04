package brevo

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

type countingReadCloser struct {
	reader io.Reader
	read   int
}

func (r *countingReadCloser) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)
	r.read += n
	return n, err
}

func (r *countingReadCloser) Close() error { return nil }

func TestSender_SendCode_BoundsErrorResponseRead(t *testing.T) {
	body := &countingReadCloser{reader: strings.NewReader(strings.Repeat("x", maxErrorResponseBytes*4))}
	sender := New("api-key", "sender@example.com", "Sender")
	sender.client = &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusInternalServerError,
				Body:       body,
				Header:     make(http.Header),
			}, nil
		}),
	}

	err := sender.SendCode(context.Background(), "user@example.com", "123456")
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "xxxx")
	assert.LessOrEqual(t, body.read, maxErrorResponseBytes+1)
}

func TestSender_SendCode_BoundsRequest(t *testing.T) {
	sender := New("api-key", "sender@example.com", "Sender")
	sender.client = &http.Client{
		Timeout: 10 * time.Millisecond,
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			_, hasDeadline := req.Context().Deadline()
			assert.True(t, hasDeadline)
			<-req.Context().Done()
			return nil, req.Context().Err()
		}),
	}

	err := sender.SendCode(context.Background(), "user@example.com", "123456")
	require.Error(t, err)
}
