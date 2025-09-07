package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"

	"insider-project/internal/services"
)

type BalanceHandler struct {
	balanceService *services.BalanceService
	logger         zerolog.Logger
}

func NewBalanceHandler(balanceService *services.BalanceService, logger zerolog.Logger) *BalanceHandler {
	return &BalanceHandler{
		balanceService: balanceService,
		logger:         logger,
	}
}

func (h *BalanceHandler) GetCurrentBalance(c *gin.Context) {
	// Get current user from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	balance, err := h.balanceService.GetBalance(c.Request.Context(), userID.(int64))
	if err != nil {
		h.logger.Error().Err(err).Int64("user_id", userID.(int64)).Msg("Failed to get balance")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve balance",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"balance": balance,
	})
}

func (h *BalanceHandler) GetBalanceHistory(c *gin.Context) {
	// Get current user from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	// Parse query parameters
	limitStr := c.DefaultQuery("limit", "50")
	offsetStr := c.DefaultQuery("offset", "0")

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil || offset < 0 {
		offset = 0
	}

	history, err := h.balanceService.GetBalanceHistory(c.Request.Context(), userID.(int64), limit, offset)
	if err != nil {
		h.logger.Error().Err(err).Int64("user_id", userID.(int64)).Msg("Failed to get balance history")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve balance history",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"history": history,
		"limit":   limit,
		"offset":  offset,
	})
}

func (h *BalanceHandler) GetBalanceAtTime(c *gin.Context) {
	// Get current user from context
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "User not authenticated",
		})
		return
	}

	// Parse time parameter
	timeStr := c.Query("at_time")
	if timeStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "at_time parameter is required",
		})
		return
	}

	atTime, err := time.Parse(time.RFC3339, timeStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid time format. Use RFC3339 format (e.g., 2006-01-02T15:04:05Z07:00)",
		})
		return
	}

	balance, err := h.balanceService.GetBalanceAtTime(c.Request.Context(), userID.(int64), atTime)
	if err != nil {
		h.logger.Error().Err(err).Int64("user_id", userID.(int64)).Msg("Failed to get balance at time")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve balance at specified time",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"balance": balance,
		"at_time": atTime,
	})
}
