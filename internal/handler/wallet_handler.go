package handler

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"wallet-service/internal/model"
	"wallet-service/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type WalletHandler struct {
	service service.WalletService
}

func NewWalletHandler(service service.WalletService) *WalletHandler {
	return &WalletHandler{service: service}
}

func (h *WalletHandler) HandleWalletOperation(c *gin.Context) {
	var operation model.WalletOperation

	if err := c.ShouldBindJSON(&operation); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request payload"})
		return
	}

	if operation.Amount <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Amount must be positive"})
		return
	}

	if err := h.service.ProcessOperation(c.Request.Context(), &operation); err != nil {

		// Проверяем текст ошибки, а не тип (т.к. ошибка могла быть обернута)
		if strings.Contains(err.Error(), "insufficient funds") {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient funds"})
			return
		}

		if strings.Contains(err.Error(), "failed to create wallet") {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create wallet"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error", "my error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Operation completed successfully"})
}

func (h *WalletHandler) GetWalletBalance(c *gin.Context) {
	walletIDStr := c.Param("walletId")

	walletID, err := uuid.Parse(walletIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid wallet ID"})
		return
	}

	balance, err := h.service.GetBalance(c.Request.Context(), walletID)
	if err != nil {

		if errors.Is(err, sql.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Wallet not found"})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal server error"})
		return
	}

	response := model.WalletBalanceResponse{
		WalletID: walletID,
		Balance:  balance,
	}

	c.JSON(http.StatusOK, response)
}
