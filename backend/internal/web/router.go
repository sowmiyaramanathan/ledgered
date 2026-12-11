package web

import (
	"ledgerd/internal/entities/packet"
	"ledgerd/internal/handlers"
	"ledgerd/internal/handlers/webooks"
	"ledgerd/util"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type WebhookDocIn struct {
	Timestamp string `header:"X-Webhook-Timestamp" required:"true"`
	Signature string `header:"X-Webhook-Signature" required:"true"`
	Source    string `header:"X-Webhook-Source" required:"true"`
	Body      packet.WebhookEvent
}

func RegisterWebhookRoutes(r chi.Router, api huma.API, wh webooks.WebhookHandler) {
	util.DocumentRoute[packet.WebhookEvent, packet.WebhookResponse, packet.ErrorResponse](
		r,
		api,
		http.MethodPost,
		"/webhook/events",
		"Receive webhook events",
		wh.Receive,
		"X-Webhook-Timestamp",
		"X-Webhook-Signature",
		"X-Webhook-Source",
	)
}

func NewRouter(handler handlers.Handler) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)

	api := humachi.New(r, huma.DefaultConfig("Ledgerd", "1.0.0"))
	RegisterWebhookRoutes(r, api, handler.Webhandler)
	return r
}
