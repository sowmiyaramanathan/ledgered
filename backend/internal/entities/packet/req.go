package packet

import (
	"ledgerd/internal/entities"

	"github.com/google/uuid"
)

type TransferReq struct {
	FromAccountID uuid.UUID
	ToAccountID   uuid.UUID
	AmountMinor   int64
}

type TransferData struct {
	FromEntry   *entities.Entry
	ToEntry     *entities.Entry
	Transaction *entities.Transaction
}

type WebhookEvent struct {
	ID   string           `json:"ID"`
	Type string           `json:"type"`
	Data WebhookEventData `json:"data"`
}

type WebhookEventData struct {
	FromAccountID uuid.UUID `json:"fromAccountID"`
	ToAccountID   uuid.UUID `json:"toAccountID"`
	AmountMinor   int64     `json:"amountMinor"`
	Currency      string    `json:"currency"`
}
