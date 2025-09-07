package worker

import (
	"context"
	"fmt"

	"github.com/rs/zerolog"

	"insider-project/internal/models"
	"insider-project/internal/repository"
)

type TransactionJob struct {
	ID              string
	Transaction     *models.Transaction
	UserRepo        repository.UserRepository
	TransactionRepo repository.TransactionRepository
	BalanceRepo     repository.BalanceRepository
	AuditRepo       repository.AuditLogRepository
	Logger          zerolog.Logger
}

func (tj *TransactionJob) GetID() string {
	return tj.ID
}

func (tj *TransactionJob) Process(ctx context.Context) error {
	// For now, we'll process without explicit database transactions
	// In a real implementation, you'd want to use database transactions

	// Process the transaction based on its type
	switch tj.Transaction.Type {
	case models.TransactionTypeCredit:
		return tj.processCredit(ctx)
	case models.TransactionTypeDebit:
		return tj.processDebit(ctx)
	case models.TransactionTypeTransfer:
		return tj.processTransfer(ctx)
	default:
		return fmt.Errorf("unknown transaction type: %s", tj.Transaction.Type)
	}
}

func (tj *TransactionJob) processCredit(ctx context.Context) error {
	// Update balance
	balance, err := tj.BalanceRepo.GetByUserID(ctx, *tj.Transaction.ToUserID)
	if err != nil {
		return fmt.Errorf("failed to get balance: %w", err)
	}

	newAmount := balance.AddAmount(tj.Transaction.Amount)

	// Update balance in database
	if err := tj.BalanceRepo.Update(ctx, balance); err != nil {
		return fmt.Errorf("failed to update balance: %w", err)
	}

	// Update transaction status
	tj.Transaction.Status = models.TransactionStatusCompleted
	if err := tj.TransactionRepo.Update(ctx, tj.Transaction); err != nil {
		return fmt.Errorf("failed to update transaction: %w", err)
	}

	// Create audit log
	auditLog := models.CreateAuditLog(
		models.EntityTypeTransaction,
		tj.Transaction.ID,
		models.ActionCredit,
		map[string]interface{}{
			"amount":      tj.Transaction.Amount,
			"new_balance": newAmount,
			"user_id":     *tj.Transaction.ToUserID,
		},
		nil,
	)
	if err := tj.AuditRepo.Create(ctx, auditLog); err != nil {
		tj.Logger.Warn().Err(err).Msg("Failed to create audit log")
	}

	return nil
}

func (tj *TransactionJob) processDebit(ctx context.Context) error {
	// Check if user has sufficient balance
	balance, err := tj.BalanceRepo.GetByUserID(ctx, *tj.Transaction.FromUserID)
	if err != nil {
		return fmt.Errorf("failed to get balance: %w", err)
	}

	if !balance.HasSufficientFunds(tj.Transaction.Amount) {
		tj.Transaction.Status = models.TransactionStatusFailed
		tj.TransactionRepo.Update(ctx, tj.Transaction)
		return fmt.Errorf("insufficient funds")
	}

	// Update balance
	newAmount, success := balance.SubtractAmount(tj.Transaction.Amount)
	if !success {
		tj.Transaction.Status = models.TransactionStatusFailed
		tj.TransactionRepo.Update(ctx, tj.Transaction)
		return fmt.Errorf("insufficient funds")
	}

	// Update balance in database
	if err := tj.BalanceRepo.Update(ctx, balance); err != nil {
		return fmt.Errorf("failed to update balance: %w", err)
	}

	// Update transaction status
	tj.Transaction.Status = models.TransactionStatusCompleted
	if err := tj.TransactionRepo.Update(ctx, tj.Transaction); err != nil {
		return fmt.Errorf("failed to update transaction: %w", err)
	}

	// Create audit log
	auditLog := models.CreateAuditLog(
		models.EntityTypeTransaction,
		tj.Transaction.ID,
		models.ActionDebit,
		map[string]interface{}{
			"amount":      tj.Transaction.Amount,
			"new_balance": newAmount,
			"user_id":     *tj.Transaction.FromUserID,
		},
		nil,
	)
	if err := tj.AuditRepo.Create(ctx, auditLog); err != nil {
		tj.Logger.Warn().Err(err).Msg("Failed to create audit log")
	}

	return nil
}

func (tj *TransactionJob) processTransfer(ctx context.Context) error {
	// Check if sender has sufficient balance
	fromBalance, err := tj.BalanceRepo.GetByUserID(ctx, *tj.Transaction.FromUserID)
	if err != nil {
		return fmt.Errorf("failed to get sender balance: %w", err)
	}

	if !fromBalance.HasSufficientFunds(tj.Transaction.Amount) {
		tj.Transaction.Status = models.TransactionStatusFailed
		tj.TransactionRepo.Update(ctx, tj.Transaction)
		return fmt.Errorf("insufficient funds")
	}

	// Get receiver balance
	toBalance, err := tj.BalanceRepo.GetByUserID(ctx, *tj.Transaction.ToUserID)
	if err != nil {
		return fmt.Errorf("failed to get receiver balance: %w", err)
	}

	// Update balances
	fromNewAmount, success := fromBalance.SubtractAmount(tj.Transaction.Amount)
	if !success {
		tj.Transaction.Status = models.TransactionStatusFailed
		tj.TransactionRepo.Update(ctx, tj.Transaction)
		return fmt.Errorf("insufficient funds")
	}

	toNewAmount := toBalance.AddAmount(tj.Transaction.Amount)

	// Update balances in database
	if err := tj.BalanceRepo.Update(ctx, fromBalance); err != nil {
		return fmt.Errorf("failed to update sender balance: %w", err)
	}
	if err := tj.BalanceRepo.Update(ctx, toBalance); err != nil {
		return fmt.Errorf("failed to update receiver balance: %w", err)
	}

	// Update transaction status
	tj.Transaction.Status = models.TransactionStatusCompleted
	if err := tj.TransactionRepo.Update(ctx, tj.Transaction); err != nil {
		return fmt.Errorf("failed to update transaction: %w", err)
	}

	// Create audit logs
	auditLogFrom := models.CreateAuditLog(
		models.EntityTypeTransaction,
		tj.Transaction.ID,
		models.ActionTransfer,
		map[string]interface{}{
			"amount":      tj.Transaction.Amount,
			"new_balance": fromNewAmount,
			"user_id":     *tj.Transaction.FromUserID,
			"direction":   "outgoing",
		},
		nil,
	)
	if err := tj.AuditRepo.Create(ctx, auditLogFrom); err != nil {
		tj.Logger.Warn().Err(err).Msg("Failed to create audit log for sender")
	}

	auditLogTo := models.CreateAuditLog(
		models.EntityTypeTransaction,
		tj.Transaction.ID,
		models.ActionTransfer,
		map[string]interface{}{
			"amount":      tj.Transaction.Amount,
			"new_balance": toNewAmount,
			"user_id":     *tj.Transaction.ToUserID,
			"direction":   "incoming",
		},
		nil,
	)
	if err := tj.AuditRepo.Create(ctx, auditLogTo); err != nil {
		tj.Logger.Warn().Err(err).Msg("Failed to create audit log for receiver")
	}

	return nil
}
