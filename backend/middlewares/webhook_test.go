package middlewares

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func makeSignature(body []byte, timestamp string, secret []byte) string {
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write(append([]byte(timestamp+"."), body...))
	return "v1=" + hex.EncodeToString(mac.Sum(nil))
}

func TestVerifyWebhookSignature(t *testing.T) {
	now := time.Now()
	secret := []byte("test-secret")
	body := []byte(`{"id":"evt_123"}`)
	timestamp := fmt.Sprint(now.Unix())

	t.Run("valid", func(t *testing.T) {
		signature := makeSignature(body, timestamp, secret)
		err := VerifyWebhookSignature(body, secret, timestamp, signature, now)
		require.NoError(t, err)
	})

	t.Run("invalid signature", func(t *testing.T) {
		err := VerifyWebhookSignature(body, secret, timestamp, "v1=abcd", now)
		require.ErrorIs(t, err, ErrInvalidSignature)
	})

	t.Run("modified payload", func(t *testing.T) {
		signature := makeSignature(body, timestamp, secret)
		err := VerifyWebhookSignature(
			[]byte(`{"id":"evt_456"}`), secret, timestamp, signature, now,
		)
		require.ErrorIs(t, err, ErrInvalidSignature)
	})

	t.Run("expired timestamp", func(t *testing.T) {
		oldTimestamp := fmt.Sprint(now.Add(-10 * time.Minute).Unix())
		signature := makeSignature(body, oldTimestamp, secret)
		err := VerifyWebhookSignature(body, secret, oldTimestamp, signature, now)
		require.ErrorIs(t, err, ErrExpiredSignature)
	})

	t.Run("missing signature", func(t *testing.T) {
		err := VerifyWebhookSignature(body, secret, timestamp, "", now)
		require.ErrorIs(t, err, ErrMissingSignature)
	})
}
