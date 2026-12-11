package services

import (
	"fmt"
	"ledgerd/internal/entities"
	"ledgerd/internal/entities/packet"
	"math"
	"testing"

	"github.com/google/uuid"
)

func TestValidateTransfer(t *testing.T) {
	accountA := uuid.New()
	accountB := uuid.New()

	tests := []struct {
		name    string
		from    int64
		to      int64
		fromID  uuid.UUID
		toID    uuid.UUID
		wantErr bool
	}{
		{
			name:   "valid transfer",
			from:   -10000,
			to:     10000,
			fromID: accountA,
			toID:   accountB,
		},
		{
			name:    "unbalanced entries",
			from:    -10000,
			to:      9000,
			fromID:  accountA,
			toID:    accountB,
			wantErr: true,
		},
		{
			name:    "positive source amount",
			from:    10000,
			to:      -10000,
			fromID:  accountA,
			toID:    accountB,
			wantErr: true,
		},
		{
			name:    "zero source amount",
			from:    0,
			to:      0,
			fromID:  accountA,
			toID:    accountB,
			wantErr: true,
		},
		{
			name:    "same account",
			from:    -10000,
			to:      10000,
			fromID:  accountA,
			toID:    accountA,
			wantErr: true,
		},
		{
			name:    "int64 minimum overflow",
			from:    math.MinInt64,
			to:      1,
			fromID:  accountA,
			toID:    accountB,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data := &packet.TransferData{
				FromEntry: &entities.Entry{
					AccountID: tt.fromID,
					Amount:    tt.from,
				},
				ToEntry: &entities.Entry{
					AccountID: tt.toID,
					Amount:    tt.to,
				},
				Transaction: &entities.Transaction{
					ID: uuid.New(),
				},
			}

			err := validateTransfer(data)

			fmt.Println("err - ", err)

			if tt.wantErr && err == nil {
				t.Fatal("expected error, got nil")
			}

			if !tt.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestValidateTransferNilInput(t *testing.T) {
	tests := []struct {
		name string
		data *packet.TransferData
	}{
		{"nil transfer", nil},
		{"nil source entry", &packet.TransferData{
			ToEntry:     &entities.Entry{},
			Transaction: &entities.Transaction{},
		}},
		{"nil destination entry", &packet.TransferData{
			FromEntry:   &entities.Entry{},
			Transaction: &entities.Transaction{},
		}},
		{"nil transaction", &packet.TransferData{
			FromEntry: &entities.Entry{},
			ToEntry:   &entities.Entry{},
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := validateTransfer(tt.data); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}
