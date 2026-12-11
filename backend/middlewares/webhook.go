package middlewares

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"time"
)

var (
	ErrSecretNotconfigured = errors.New("webhook secret not configured")
	ErrMissingSignature    = errors.New("missing signature")
	ErrInvalidSignature    = errors.New("invalid signature")
	ErrExpiredSignature    = errors.New("expired signature")
	ErrInvalidTimestamp    = errors.New("invalid timestamp")
)

func VerifyWebhookSignature(body, secret []byte, timestampHeader, signHeader string, now time.Time) (err error) {
	if len(secret) == 0 {
		return ErrSecretNotconfigured
	}

	if timestampHeader == "" || signHeader == "" {
		return ErrMissingSignature
	}

	timestamp, err := strconv.ParseInt(timestampHeader, 10, 64)
	if err != nil {
		return ErrInvalidTimestamp
	}

	signedAt := time.Unix(timestamp, 0)

	if now.Sub(signedAt) > 5*time.Minute || signedAt.Sub(now) > 5*time.Minute {
		return ErrExpiredSignature
	}

	if !strings.HasPrefix(signHeader, "v1=") {
		slog.Debug("signature missing prefix")
		return ErrInvalidSignature
	}

	provided, err := hex.DecodeString(strings.TrimPrefix(signHeader, "v1="))
	if err != nil {
		slog.Debug("error decoding signature string", "error", err)
		return ErrInvalidSignature
	}

	msg := append([]byte(timestampHeader+"."), body...)
	mac := hmac.New(sha256.New, secret)
	mac.Write(msg)

	if !hmac.Equal(provided, mac.Sum(nil)) {
		return ErrInvalidSignature
	}

	return
}
