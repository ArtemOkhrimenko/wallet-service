package service

import (
	"context"
	"database/sql"
	"errors"

	"wallet-service/internal/model"
	"wallet-service/internal/repository"

	"github.com/google/uuid"
)

type WalletService interface {
	ProcessOperation(ctx context.Context, operation *model.WalletOperation) error
	GetBalance(ctx context.Context, walletID uuid.UUID) (int64, error)
}

type walletService struct {
	repo repository.WalletRepository
	tx   repository.TxManager
}

func NewWalletService(repo repository.WalletRepository, tx repository.TxManager) WalletService {
	return &walletService{repo: repo, tx: tx}
}

func (s *walletService) ProcessOperation(ctx context.Context, operation *model.WalletOperation) error {
	return s.tx.ExecuteInTx(ctx, func(ctx context.Context) error {

		_, err := s.repo.GetWallet(ctx, operation.WalletID)

		switch {
		case errors.Is(err, sql.ErrNoRows):
			errR := s.repo.CreateWallet(ctx, operation.WalletID)
			if errR != nil {
				return errR
			}
		case err != nil:
			return err
		}

		var amount int64
		switch operation.OperationType {
		case model.DEPOSIT:
			amount = operation.Amount
		case model.WITHDRAW:
			amount = -operation.Amount
		default:
			return errors.New("invalid operation type")
		}

		return s.repo.UpdateWalletBalance(ctx, operation.WalletID, amount)
	})
}

func (s *walletService) GetBalance(ctx context.Context, walletID uuid.UUID) (int64, error) {
	wallet, err := s.repo.GetWallet(ctx, walletID)
	if err != nil {
		return 0, err
	}

	if wallet == nil {
		return 0, errors.New("wallet not found")
	}

	return wallet.Balance, nil
}
