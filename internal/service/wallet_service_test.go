package service

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"wallet-service/internal/model"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockWalletRepository struct {
	mock.Mock
}

func (m *MockWalletRepository) GetWallet(ctx context.Context, id uuid.UUID) (*model.Wallet, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*model.Wallet), args.Error(1)
}

func (m *MockWalletRepository) UpdateWalletBalance(ctx context.Context, id uuid.UUID, amount int64) error {
	args := m.Called(ctx, id, amount)
	return args.Error(0)
}

func (m *MockWalletRepository) CreateWallet(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// MockTxManager мок менеджера транзакций для тестов сервиса
type MockTxManager struct {
	mock.Mock
}

func (m *MockTxManager) ExecuteInTx(ctx context.Context, fn func(context.Context) error) error {
	_ = m.Called(ctx, fn)
	return fn(ctx)
}

func TestWalletService_ProcessOperation_Success(t *testing.T) {
	t.Run("deposit to existing wallet", func(t *testing.T) {
		repoMock := &MockWalletRepository{}
		txMock := &MockTxManager{}
		service := NewWalletService(repoMock, txMock)

		walletID := uuid.New()
		operation := &model.WalletOperation{
			WalletID:      walletID,
			OperationType: model.DEPOSIT,
			Amount:        100,
		}

		existingWallet := &model.Wallet{ID: walletID, Balance: 50}

		repoMock.On("GetWallet", mock.Anything, walletID).Return(existingWallet, nil)
		repoMock.On("UpdateWalletBalance", mock.Anything, walletID, int64(100)).Return(nil)
		txMock.On("ExecuteInTx", mock.Anything, mock.Anything).Return(nil)

		err := service.ProcessOperation(context.Background(), operation)

		assert.NoError(t, err)
		repoMock.AssertExpectations(t)
		txMock.AssertExpectations(t)
	})

	t.Run("withdraw from existing wallet with sufficient funds", func(t *testing.T) {
		repoMock := &MockWalletRepository{}
		txMock := &MockTxManager{}
		service := NewWalletService(repoMock, txMock)

		walletID := uuid.New()
		operation := &model.WalletOperation{
			WalletID:      walletID,
			OperationType: model.WITHDRAW,
			Amount:        30,
		}

		existingWallet := &model.Wallet{ID: walletID, Balance: 100}

		repoMock.On("GetWallet", mock.Anything, walletID).Return(existingWallet, nil)
		repoMock.On("UpdateWalletBalance", mock.Anything, walletID, int64(-30)).Return(nil)
		txMock.On("ExecuteInTx", mock.Anything, mock.Anything).Return(nil)

		err := service.ProcessOperation(context.Background(), operation)

		assert.NoError(t, err)
		repoMock.AssertExpectations(t)
		txMock.AssertExpectations(t)
	})

	t.Run("create new wallet on first deposit", func(t *testing.T) {
		repoMock := &MockWalletRepository{}
		txMock := &MockTxManager{}
		service := NewWalletService(repoMock, txMock)

		walletID := uuid.New()
		operation := &model.WalletOperation{
			WalletID:      walletID,
			OperationType: model.DEPOSIT,
			Amount:        100,
		}

		repoMock.On("GetWallet", mock.Anything, walletID).Return(nil, sql.ErrNoRows)
		repoMock.On("CreateWallet", mock.Anything, walletID).Return(nil)
		repoMock.On("UpdateWalletBalance", mock.Anything, walletID, int64(100)).Return(nil)
		txMock.On("ExecuteInTx", mock.Anything, mock.Anything).Return(nil)

		err := service.ProcessOperation(context.Background(), operation)

		assert.NoError(t, err)
		repoMock.AssertExpectations(t)
		txMock.AssertExpectations(t)
	})
}

func TestWalletService_ProcessOperation_Errors(t *testing.T) {
	t.Run("insufficient funds on withdraw", func(t *testing.T) {
		repoMock := &MockWalletRepository{}
		txMock := &MockTxManager{}
		service := NewWalletService(repoMock, txMock)

		walletID := uuid.New()
		operation := &model.WalletOperation{
			WalletID:      walletID,
			OperationType: model.WITHDRAW,
			Amount:        100,
		}

		existingWallet := &model.Wallet{ID: walletID, Balance: 50}

		repoMock.On("GetWallet", mock.Anything, walletID).Return(existingWallet, nil)
		repoMock.On("UpdateWalletBalance", mock.Anything, walletID, int64(-100)).
			Return(errors.New("insufficient funds"))
		txMock.On("ExecuteInTx", mock.Anything, mock.Anything).Return(nil)

		err := service.ProcessOperation(context.Background(), operation)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "insufficient funds")
		repoMock.AssertExpectations(t)
	})

	t.Run("invalid operation type", func(t *testing.T) {
		repoMock := &MockWalletRepository{}
		txMock := &MockTxManager{}
		service := NewWalletService(repoMock, txMock)

		walletID := uuid.New()
		operation := &model.WalletOperation{
			WalletID:      walletID,
			OperationType: "INVALID_TYPE",
			Amount:        100,
		}

		existingWallet := &model.Wallet{ID: walletID, Balance: 50}

		repoMock.On("GetWallet", mock.Anything, walletID).Return(existingWallet, nil)
		txMock.On("ExecuteInTx", mock.Anything, mock.Anything).Return(nil)

		err := service.ProcessOperation(context.Background(), operation)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid operation type")
		repoMock.AssertNotCalled(t, "UpdateWalletBalance")
	})

	t.Run("error creating new wallet", func(t *testing.T) {
		repoMock := &MockWalletRepository{}
		txMock := &MockTxManager{}
		service := NewWalletService(repoMock, txMock)

		walletID := uuid.New()
		operation := &model.WalletOperation{
			WalletID:      walletID,
			OperationType: model.DEPOSIT,
			Amount:        100,
		}

		repoMock.On("GetWallet", mock.Anything, walletID).Return(nil, sql.ErrNoRows)
		repoMock.On("CreateWallet", mock.Anything, walletID).
			Return(errors.New("database error"))
		txMock.On("ExecuteInTx", mock.Anything, mock.Anything).Return(nil)

		err := service.ProcessOperation(context.Background(), operation)

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "database error")
		repoMock.AssertNotCalled(t, "UpdateWalletBalance")
	})
}

func TestWalletService_GetBalance(t *testing.T) {
	t.Run("successful get balance", func(t *testing.T) {
		repoMock := &MockWalletRepository{}
		txMock := &MockTxManager{}
		service := NewWalletService(repoMock, txMock)

		walletID := uuid.New()
		expectedWallet := &model.Wallet{
			ID:      walletID,
			Balance: 150,
		}

		repoMock.On("GetWallet", mock.Anything, walletID).Return(expectedWallet, nil)

		balance, err := service.GetBalance(context.Background(), walletID)

		assert.NoError(t, err)
		assert.Equal(t, int64(150), balance)
		repoMock.AssertExpectations(t)
	})

	t.Run("wallet not found", func(t *testing.T) {
		repoMock := &MockWalletRepository{}
		txMock := &MockTxManager{}
		service := NewWalletService(repoMock, txMock)

		walletID := uuid.New()

		repoMock.On("GetWallet", mock.Anything, walletID).Return(nil, sql.ErrNoRows)

		balance, err := service.GetBalance(context.Background(), walletID)

		assert.Error(t, err)
		assert.Equal(t, int64(0), balance)
		assert.Contains(t, err.Error(), "wallet not found")
	})

	t.Run("repository error", func(t *testing.T) {
		repoMock := &MockWalletRepository{}
		txMock := &MockTxManager{}
		service := NewWalletService(repoMock, txMock)

		walletID := uuid.New()

		repoMock.On("GetWallet", mock.Anything, walletID).Return(nil, errors.New("db connection failed"))

		balance, err := service.GetBalance(context.Background(), walletID)

		assert.Error(t, err)
		assert.Equal(t, int64(0), balance)
		assert.Contains(t, err.Error(), "db connection failed")
	})
}
