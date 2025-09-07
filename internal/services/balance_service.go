package services

import (
	"context"
	"fmt"
	"time"

	"github.com/rs/zerolog"

	"insider-project/internal/models"
	"insider-project/internal/repository"
)

type BalanceService struct {
	balanceRepo repository.BalanceRepository
	auditRepo   repository.AuditLogRepository
	logger      zerolog.Logger
}

func NewBalanceService(
	balanceRepo repository.BalanceRepository,
	auditRepo repository.AuditLogRepository,
	logger zerolog.Logger,
) *BalanceService {
	return &BalanceService{
		balanceRepo: balanceRepo,
		auditRepo:   auditRepo,
		logger:      logger,
	}
}

func (s *BalanceService) GetBalance(ctx context.Context, userID int64) (*models.Balance, error) {
	balance, err := s.balanceRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get balance: %w", err)
	}

	return balance, nil
}

func (s *BalanceService) GetBalanceHistory(ctx context.Context, userID int64, limit, offset int) ([]*models.BalanceHistory, error) {
	history, err := s.balanceRepo.GetHistory(ctx, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get balance history: %w", err)
	}

	return history, nil
}

func (s *BalanceService) GetBalanceAtTime(ctx context.Context, userID int64, atTime time.Time) (*models.Balance, error) {
	balance, err := s.balanceRepo.GetBalanceAtTime(ctx, userID, atTime)
	if err != nil {
		return nil, fmt.Errorf("failed to get balance at time: %w", err)
	}

	return balance, nil
}

func (s *BalanceService) UpdateBalance(ctx context.Context, userID int64, amount int64) (*models.Balance, error) {
	balance := &models.Balance{
		UserID: userID,
		Amount: amount,
	}

	if err := s.balanceRepo.Update(ctx, balance); err != nil {
		return nil, fmt.Errorf("failed to update balance: %w", err)
	}

	// Create audit log
	auditLog := models.CreateAuditLog(
		models.EntityTypeBalance,
		userID,
		models.ActionUpdate,
		map[string]interface{}{
			"amount": amount,
			"user_id": userID,
		},
		nil,
	)
	if err := s.auditRepo.Create(ctx, auditLog); err != nil {
		s.logger.Warn().Err(err).Msg("Failed to create audit log")
	}

	s.logger.Info().
		Int64("user_id", userID).
		Int64("amount", amount).
		Msg("Balance updated")

	return balance, nil
}

func (s *BalanceService) AddToBalance(ctx context.Context, userID int64, amount int64) (*models.Balance, error) {
	if amount <= 0 {
		return nil, fmt.Errorf("amount must be greater than 0")
	}

	balance, err := s.balanceRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get balance: %w", err)
	}

	newAmount := balance.AddAmount(amount)

	if err := s.balanceRepo.Update(ctx, balance); err != nil {
		return nil, fmt.Errorf("failed to update balance: %w", err)
	}

	// Create audit log
	auditLog := models.CreateAuditLog(
		models.EntityTypeBalance,
		userID,
		models.ActionCredit,
		map[string]interface{}{
			"amount": amount,
			"new_balance": newAmount,
			"user_id": userID,
		},
		nil,
	)
	if err := s.auditRepo.Create(ctx, auditLog); err != nil {
		s.logger.Warn().Err(err).Msg("Failed to create audit log")
	}

	s.logger.Info().
		Int64("user_id", userID).
		Int64("amount", amount).
		Int64("new_balance", newAmount).
		Msg("Amount added to balance")

	return balance, nil
}

func (s *BalanceService) SubtractFromBalance(ctx context.Context, userID int64, amount int64) (*models.Balance, error) {
	if amount <= 0 {
		return nil, fmt.Errorf("amount must be greater than 0")
	}

	balance, err := s.balanceRepo.GetByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get balance: %w", err)
	}

	if !balance.HasSufficientFunds(amount) {
		return nil, fmt.Errorf("insufficient funds")
	}

	newAmount, success := balance.SubtractAmount(amount)
	if !success {
		return nil, fmt.Errorf("insufficient funds")
	}

	if err := s.balanceRepo.Update(ctx, balance); err != nil {
		return nil, fmt.Errorf("failed to update balance: %w", err)
	}

	// Create audit log
	auditLog := models.CreateAuditLog(
		models.EntityTypeBalance,
		userID,
		models.ActionDebit,
		map[string]interface{}{
			"amount": amount,
			"new_balance": newAmount,
			"user_id": userID,
		},
		nil,
	)
	if err := s.auditRepo.Create(ctx, auditLog); err != nil {
		s.logger.Warn().Err(err).Msg("Failed to create audit log")
	}

	s.logger.Info().
		Int64("user_id", userID).
		Int64("amount", amount).
		Int64("new_balance", newAmount).
		Msg("Amount subtracted from balance")

	return balance, nil
}

func (s *BalanceService) HasSufficientFunds(ctx context.Context, userID int64, amount int64) (bool, error) {
	balance, err := s.balanceRepo.GetByUserID(ctx, userID)
	if err != nil {
		return false, fmt.Errorf("failed to get balance: %w", err)
	}

	return balance.HasSufficientFunds(amount), nil
}
