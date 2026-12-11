package handlers

import (
	v1 "ledgerd/internal/handlers/v1"
	"ledgerd/internal/handlers/webooks"
	"ledgerd/internal/services"
)

type Handler struct {
	V1         v1.HandlerV1
	Webhandler webooks.WebhookHandler
}

func New(s *services.Service, secret string) *Handler {
	return &Handler{
		V1:         v1.New(s),
		Webhandler: webooks.NewWebhookHandler(s, secret),
	}
}
