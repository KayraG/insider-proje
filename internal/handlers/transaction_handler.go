package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"

	"insider-project/internal/models"
	"insider-project/internal/services"
)

type TransactionHandler struct {
	transactionService *services.TransactionService
	logger             zerolog.Logger
}

func NewTransactionHandler(transactionService *services.TransactionService, logger zerolog.Logger) *TransactionHandler {
	return &TransactionHandler{
		transactionService: transactionService,
		logger:             logger,
	}
}

func (h *TransactionHandler) Credit(c *gin.Context) {
	var req struct {
		UserID      int64  `json:"user_id" binding:"required"`
		Amount      int64  `json:"amount" binding:"required,gt=0"`
		Description string `json:"description"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	transaction, err := h.transactionService.Credit(c.Request.Context(), req.UserID, req.Amount, req.Description)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to credit account")
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":     "Credit transaction created successfully",
		"transaction": transaction,
	})
}

func (h *TransactionHandler) Debit(c *gin.Context) {
	var req struct {
		UserID      int64  `json:"user_id" binding:"required"`
		Amount      int64  `json:"amount" binding:"required,gt=0"`
		Description string `json:"description"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	transaction, err := h.transactionService.Debit(c.Request.Context(), req.UserID, req.Amount, req.Description)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to debit account")
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":     "Debit transaction created successfully",
		"transaction": transaction,
	})
}

func (h *TransactionHandler) Transfer(c *gin.Context) {
	var req models.TransferRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	// Get current user from context
	currentUserID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	fromUserID := currentUserID.(int64)

	transaction, err := h.transactionService.Transfer(c.Request.Context(), fromUserID, req.ToUserID, req.Amount, req.Description)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to transfer funds")
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":     "Transfer transaction created successfully",
		"transaction": transaction,
	})
}

func (h *TransactionHandler) GetHistory(c *gin.Context) {
	var req models.TransactionHistoryRequest

	// Parse query parameters
	if userIDStr := c.Query("user_id"); userIDStr != "" {
		if userID, err := strconv.ParseInt(userIDStr, 10, 64); err == nil {
			req.UserID = &userID
		}
	}

	if typeStr := c.Query("type"); typeStr != "" {
		transactionType := models.TransactionType(typeStr)
		req.Type = &transactionType
	}

	if statusStr := c.Query("status"); statusStr != "" {
		status := models.TransactionStatus(statusStr)
		req.Status = &status
	}

	if startDateStr := c.Query("start_date"); startDateStr != "" {
		if startDate, err := time.Parse(time.RFC3339, startDateStr); err == nil {
			req.StartDate = &startDate
		}
	}

	if endDateStr := c.Query("end_date"); endDateStr != "" {
		if endDate, err := time.Parse(time.RFC3339, endDateStr); err == nil {
			req.EndDate = &endDate
		}
	}

	if limitStr := c.Query("limit"); limitStr != "" {
		if limit, err := strconv.Atoi(limitStr); err == nil {
			req.Limit = limit
		}
	}

	if offsetStr := c.Query("offset"); offsetStr != "" {
		if offset, err := strconv.Atoi(offsetStr); err == nil {
			req.Offset = offset
		}
	}

	transactions, err := h.transactionService.GetTransactionHistory(c.Request.Context(), &req)
	if err != nil {
		h.logger.Error().Err(err).Msg("Failed to get transaction history")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve transaction history",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"transactions": transactions,
		"limit":        req.Limit,
		"offset":       req.Offset,
	})
}

func (h *TransactionHandler) GetTransaction(c *gin.Context) {
	transactionIDStr := c.Param("id")
	transactionID, err := strconv.ParseInt(transactionIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid transaction ID",
		})
		return
	}

	transaction, err := h.transactionService.GetTransaction(c.Request.Context(), transactionID)
	if err != nil {
		h.logger.Error().Err(err).Int64("transaction_id", transactionID).Msg("Failed to get transaction")
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Transaction not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"transaction": transaction,
	})
}

func (h *TransactionHandler) CancelTransaction(c *gin.Context) {
	transactionIDStr := c.Param("id")
	transactionID, err := strconv.ParseInt(transactionIDStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid transaction ID",
		})
		return
	}

	err = h.transactionService.CancelTransaction(c.Request.Context(), transactionID)
	if err != nil {
		h.logger.Error().Err(err).Int64("transaction_id", transactionID).Msg("Failed to cancel transaction")
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Transaction cancelled successfully",
	})
}
