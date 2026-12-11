package webooks

import (
	"ledgerd/internal/services"
	"net/http"
)

type webhookHandler struct {
	service services.Service
	secret  []byte
}

type WebhookHandler interface {
	Receive(w http.ResponseWriter, r *http.Request)
}

func NewWebhookHandler(svc *services.Service, secret string) WebhookHandler {
	return &webhookHandler{
		service: *svc,
		secret:  []byte(secret),
	}
}
