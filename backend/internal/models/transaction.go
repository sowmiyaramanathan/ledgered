package models

import (
	"context"
	"ledgerd/apperrors"
	"ledgerd/internal/entities"
	"log/slog"
)

func (m *model) CreateTransaction(ctx context.Context, txn *entities.Transaction) (err error) {
	err = m.DB.WithContext(ctx).Create(&txn).Error
	if err != nil {
		slog.Warn("error while creating transaction", "error", err)
		return apperrors.DBError
	}

	return
}
