package webooks

import (
	"encoding/json"
	"errors"
	"io"
	"ledgerd/apperrors"
	"ledgerd/internal/entities/packet"
	"ledgerd/middlewares"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

func (wh *webhookHandler) Receive(w http.ResponseWriter, r *http.Request) {
	if len(wh.secret) == 0 {
		slog.Info("secret is empty")
		writeJSON(w, http.StatusInternalServerError, packet.ErrorResponse{Message: "webhook configuration error"})
		return
	}

	if r.Body == http.NoBody {
		writeJSON(w, http.StatusBadRequest, packet.ErrorResponse{Message: "empty body"})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	rawPayload, err := io.ReadAll(r.Body)
	if err != nil {
		slog.Warn("error reading body", "error", err)
		writeJSON(w, http.StatusRequestEntityTooLarge, packet.ErrorResponse{Message: err.Error()})
		return
	}

	err = middlewares.VerifyWebhookSignature(rawPayload, wh.secret, r.Header.Get("x-Webhook-Timestamp"), r.Header.Get("X-Webhook-Signature"), time.Now())
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, packet.ErrorResponse{Message: err.Error()})
		return
	}

	source := strings.TrimSpace(r.Header.Get("X-Webhook-Source"))
	if source == "" {
		writeJSON(w, http.StatusBadRequest, packet.ErrorResponse{Message: "missing webhook source"})
		return
	}

	var event *packet.WebhookEvent
	decoder := json.NewDecoder(strings.NewReader(string(rawPayload)))
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&event); err != nil {
		writeJSON(w, http.StatusBadRequest, packet.ErrorResponse{Message: err.Error()})
		return
	}

	// reject trailing json
	var extra interface{}
	if err = decoder.Decode(&extra); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, packet.ErrorResponse{Message: "invalid webhook payload"})
		return
	}

	duplicate, err := wh.service.ProcessEvent(r.Context(), event, source, rawPayload)
	if err != nil {
		switch {
		case errors.Is(err, apperrors.SInvalidReqError), errors.Is(err, apperrors.SUnsupportedEvent):
			writeJSON(w, http.StatusBadRequest, packet.ErrorResponse{Message: err.Error()})

		case errors.Is(err, apperrors.SAccountNotFoundErr):
			writeJSON(w, http.StatusUnprocessableEntity, packet.ErrorResponse{Message: err.Error()})

		case errors.Is(err, apperrors.SCurrencyMismatchErr):
			writeJSON(w, http.StatusUnprocessableEntity, packet.ErrorResponse{Message: err.Error()})

		case errors.Is(err, apperrors.MDuplicatePayloadMismatch):
			writeJSON(w, http.StatusConflict, packet.ErrorResponse{Message: err.Error()})

		default:
			writeJSON(w, http.StatusInternalServerError,
				packet.ErrorResponse{Message: "event processing failed"})
		}

		return
	}

	writeJSON(w, http.StatusOK, packet.WebhookResponse{
		Message:   "event accepted",
		Duplicate: duplicate,
	})
}

func writeJSON(w http.ResponseWriter, status int, body interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
