package repository

import (
	"context"

	"wallet-service/internal/model"

	"github.com/google/uuid"
)

type WalletRepository interface {
	GetWallet(ctx context.Context, id uuid.UUID) (*model.Wallet, error)
	UpdateWalletBalance(ctx context.Context, id uuid.UUID, amount int64) error
	CreateWallet(ctx context.Context, id uuid.UUID) error
}
