package handler

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"wallet-service/internal/model"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockWalletService мок сервиса
type MockWalletService struct {
	mock.Mock
}

func (m *MockWalletService) ProcessOperation(ctx context.Context, operation *model.WalletOperation) error {
	args := m.Called(ctx, operation)
	return args.Error(0)
}

func (m *MockWalletService) GetBalance(ctx context.Context, walletID uuid.UUID) (int64, error) {
	args := m.Called(ctx, walletID)
	return args.Get(0).(int64), args.Error(1)
}

func TestWalletHandler_HandleWalletOperation(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("successful deposit", func(t *testing.T) {
		serviceMock := &MockWalletService{}
		handler := NewWalletHandler(serviceMock)

		walletID := uuid.New()
		operation := model.WalletOperation{
			WalletID:      walletID,
			OperationType: model.DEPOSIT,
			Amount:        100,
		}

		serviceMock.On("ProcessOperation", mock.Anything, &operation).Return(nil)

		body, _ := json.Marshal(operation)
		req := httptest.NewRequest("POST", "/api/v1/wallet", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router := gin.Default()
		router.POST("/api/v1/wallet", handler.HandleWalletOperation)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		serviceMock.AssertExpectations(t)
	})

	t.Run("invalid JSON", func(t *testing.T) {
		serviceMock := &MockWalletService{}
		handler := NewWalletHandler(serviceMock)

		req := httptest.NewRequest("POST", "/api/v1/wallet", bytes.NewReader([]byte("invalid json")))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router := gin.Default()
		router.POST("/api/v1/wallet", handler.HandleWalletOperation)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		serviceMock.AssertNotCalled(t, "ProcessOperation")
	})

	t.Run("insufficient funds", func(t *testing.T) {
		serviceMock := &MockWalletService{}
		handler := NewWalletHandler(serviceMock)

		walletID := uuid.New()
		operation := model.WalletOperation{
			WalletID:      walletID,
			OperationType: model.WITHDRAW,
			Amount:        100,
		}

		serviceMock.On("ProcessOperation", mock.Anything, &operation).
			Return(errors.New("insufficient funds"))

		body, _ := json.Marshal(operation)
		req := httptest.NewRequest("POST", "/api/v1/wallet", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router := gin.Default()
		router.POST("/api/v1/wallet", handler.HandleWalletOperation)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		serviceMock.AssertExpectations(t)
	})

	t.Run("negative amount", func(t *testing.T) {
		serviceMock := &MockWalletService{}
		handler := NewWalletHandler(serviceMock)

		walletID := uuid.New()
		operation := model.WalletOperation{
			WalletID:      walletID,
			OperationType: model.DEPOSIT,
			Amount:        -50,
		}

		body, _ := json.Marshal(operation)
		req := httptest.NewRequest("POST", "/api/v1/wallet", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router := gin.Default()
		router.POST("/api/v1/wallet", handler.HandleWalletOperation)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		serviceMock.AssertNotCalled(t, "ProcessOperation")
	})
}

func TestWalletHandler_GetWalletBalance(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("successful get balance", func(t *testing.T) {
		serviceMock := &MockWalletService{}
		handler := NewWalletHandler(serviceMock)

		walletID := uuid.New()
		expectedBalance := int64(200)

		serviceMock.On("GetBalance", mock.Anything, walletID).Return(expectedBalance, nil)

		req := httptest.NewRequest("GET", "/api/v1/wallets/"+walletID.String(), nil)
		w := httptest.NewRecorder()

		router := gin.Default()
		router.GET("/api/v1/wallets/:walletId", handler.GetWalletBalance)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response model.WalletBalanceResponse
		json.Unmarshal(w.Body.Bytes(), &response)

		assert.Equal(t, walletID, response.WalletID)
		assert.Equal(t, expectedBalance, response.Balance)
		serviceMock.AssertExpectations(t)
	})

	t.Run("wallet not found", func(t *testing.T) {
		serviceMock := &MockWalletService{}
		handler := NewWalletHandler(serviceMock)

		walletID := uuid.New()

		serviceMock.On("GetBalance", mock.Anything, walletID).Return(int64(0), sql.ErrNoRows)

		req := httptest.NewRequest("GET", "/api/v1/wallets/"+walletID.String(), nil)
		w := httptest.NewRecorder()

		router := gin.Default()
		router.GET("/api/v1/wallets/:walletId", handler.GetWalletBalance)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
		serviceMock.AssertExpectations(t)
	})

	t.Run("invalid wallet ID", func(t *testing.T) {
		serviceMock := &MockWalletService{}
		handler := NewWalletHandler(serviceMock)

		req := httptest.NewRequest("GET", "/api/v1/wallets/invalid-uuid", nil)
		w := httptest.NewRecorder()

		router := gin.Default()
		router.GET("/api/v1/wallets/:walletId", handler.GetWalletBalance)
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		serviceMock.AssertNotCalled(t, "GetBalance")
	})
}
