package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"wallet-service/internal/model"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type WalletRepositoryPostgres struct {
	db *sqlx.DB
}

func NewWalletRepositoryPostgres(db *sqlx.DB) *WalletRepositoryPostgres {
	return &WalletRepositoryPostgres{db: db}
}

func (r *WalletRepositoryPostgres) GetWallet(ctx context.Context, id uuid.UUID) (*model.Wallet, error) {
	var wallet model.Wallet
	query := `SELECT id, balance, created_at, updated_at FROM wallets WHERE id = $1`

	extCtx := FromContext(ctx, r.db)
	row := extCtx.QueryRowxContext(ctx, query, id)
	err := row.Scan(&wallet.ID, &wallet.Balance, &wallet.CreatedAt, &wallet.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, sql.ErrNoRows
		}
		return nil, fmt.Errorf("failed to scan wallet: %w", err)
	}

	return &wallet, nil
}

func (r *WalletRepositoryPostgres) UpdateWalletBalance(ctx context.Context, id uuid.UUID, amount int64) error {
	query := `
		UPDATE wallets 
		SET balance = balance + $1, updated_at = NOW()
		WHERE id = $2
		RETURNING balance
	`

	var newBalance int64

	extCtx := FromContext(ctx, r.db)
	err := extCtx.QueryRowxContext(ctx, query, amount, id).Scan(&newBalance)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("failed to update balance: %w", err)
		}

		if strings.Contains(err.Error(), "violates check constraint") {
			return errors.New("insufficient funds")
		}
		return fmt.Errorf("failed to update wallet: %w", err)
	}

	if newBalance < 0 {
		return errors.New("insufficient funds")
	}

	return nil
}

func (r *WalletRepositoryPostgres) CreateWallet(ctx context.Context, id uuid.UUID) error {
	query := `INSERT INTO wallets (id, balance, created_at, updated_at) VALUES ($1, 0, NOW(), NOW())`

	extCtx := FromContext(ctx, r.db)

	_, err := extCtx.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to create wallet: %w", err)
	}
	return nil
}
