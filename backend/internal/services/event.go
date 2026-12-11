package services

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"ledgerd/apperrors"
	"ledgerd/internal/entities"
	"ledgerd/internal/entities/packet"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

func (s *service) ProcessEvent(ctx context.Context, event *packet.WebhookEvent, source string, rawPayload []byte) (duplicate bool, err error) {
	source = strings.TrimSpace(source)
	if source == "" || event.ID == "" {
		slog.Info("empty source/event ID")
		return
	}

	if event.Type != "transfer.completed" {
		return
	}

	data := event.Data
	if data.AmountMinor <= 0 ||
		data.FromAccountID == uuid.Nil ||
		data.ToAccountID == uuid.Nil ||
		data.FromAccountID == data.ToAccountID {
		return
	}

	fromAcc, err := s.model.GetAccountByID(ctx, data.FromAccountID)
	if err != nil {
		return
	}

	fmt.Println("from", fromAcc)

	toAcc, err := s.model.GetAccountByID(ctx, data.ToAccountID)
	if err != nil {
		return
	}

	if fromAcc == nil || toAcc == nil {
		return false, apperrors.SAccountNotFoundErr
	}

	if fromAcc.ID == toAcc.ID {
		return false, apperrors.SSameAccoutErr
	}

	if fromAcc.Currency != toAcc.Currency {
		return false, apperrors.SCurrencyMismatchErr
	}

	hash := sha256.Sum256(rawPayload)
	payloadHash := hex.EncodeToString(hash[:])
	now := time.Now()

	transferData := &packet.TransferData{
		FromEntry: &entities.Entry{
			ID:        uuid.New(),
			AccountID: fromAcc.ID,
			Amount:    -data.AmountMinor,
			CreatedAt: now,
		},
		ToEntry: &entities.Entry{
			ID:        uuid.New(),
			AccountID: toAcc.ID,
			Amount:    data.AmountMinor,
			CreatedAt: now,
		},
		Transaction: &entities.Transaction{
			ID:          uuid.New(),
			CreatedAt:   now,
			Description: "webhook " + event.ID,
		},
	}
	if err := validateTransfer(transferData); err != nil {
		return false, err
	}

	payload := datatypes.JSON(rawPayload)
	webhookEvent := &entities.Event{
		ID:              uuid.New(),
		Source:          source,
		ExternalEventID: event.ID,
		EventType:       event.Type,
		Payload:         payload,
		PayloadHash:     payloadHash,
		Status:          entities.EventStatusReceived,
		ReceivedAt:      now,
	}

	if duplicate, err = s.model.CreateTransferFromEvent(ctx, transferData, webhookEvent); err != nil {
		return false, err
	}

	return duplicate, err
}
