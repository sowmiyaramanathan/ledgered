package services

import (
	"context"
	"ledgerd/internal/entities/packet"
	models "ledgerd/internal/models"
)

type service struct {
	model models.Model
}

type Service interface {
	RecordTransaction(ctx context.Context, req *packet.TransferReq) (err error)
	ProcessEvent(ctx context.Context, event *packet.WebhookEvent, source string, rawPayload []byte) (duplicate bool, err error)
}

func New(m *models.Model) Service {
	return &service{
		model: *m,
	}
}
