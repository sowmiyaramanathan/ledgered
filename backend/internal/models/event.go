package models

import (
	"context"
	"ledgerd/apperrors"
	"ledgerd/internal/entities"
	"ledgerd/internal/entities/packet"
	"time"

	"gorm.io/gorm"
)

func (m *model) CreateTransferFromEvent(ctx context.Context, transfer *packet.TransferData, event *entities.Event) (duplicate bool, err error) {

	err = m.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(event).Error; err != nil {
			return apperrors.DBError.SetError(err)
		}

		// Assign the transaction ID to the entries before inserting them
		transfer.FromEntry.TransactionID = transfer.Transaction.ID
		transfer.ToEntry.TransactionID = transfer.Transaction.ID

		if err := tx.Create(transfer.Transaction).Error; err != nil {
			return apperrors.DBError.SetError(err)
		}

		if err := tx.Create(transfer.FromEntry).Error; err != nil {
			return apperrors.DBError.SetError(err)
		}

		if err := tx.Create(transfer.ToEntry).Error; err != nil {
			return apperrors.DBError.SetError(err)
		}

		if err := tx.Model(&entities.Event{}).Where("id = ?", event.ID).Updates(map[string]interface{}{
			"status":     entities.EventStatusProcessed,
			"updated_at": time.Now(),
		}).Error; err != nil {
			return apperrors.DBError.SetError(err)
		}

		return nil
	})

	if err == nil {
		return false, nil
	}

	var existing entities.Event

	findErr := m.DB.WithContext(ctx).
		Where(
			"source = ? AND external_event_id = ?",
			event.Source,
			event.ExternalEventID,
		).
		First(&existing).Error

	if findErr == nil {
		if existing.PayloadHash != event.PayloadHash {
			return false, apperrors.MDuplicatePayloadMismatch
		}

		if existing.Status == entities.EventStatusProcessed {
			return true, nil
		}
	}

	return false, err
}
