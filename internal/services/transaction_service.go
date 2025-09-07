package services

import (
	"context"
	"fmt"

	"github.com/rs/zerolog"

	"insider-project/internal/models"
	"insider-project/internal/repository"
	"insider-project/internal/worker"
)

type TransactionService struct {
	transactionRepo repository.TransactionRepository
	balanceRepo     repository.BalanceRepository
	auditRepo       repository.AuditLogRepository
	workerPool      *worker.WorkerPool
	logger          zerolog.Logger
}

func NewTransactionService(
	transactionRepo repository.TransactionRepository,
	balanceRepo repository.BalanceRepository,
	auditRepo repository.AuditLogRepository,
	logger zerolog.Logger,
) *TransactionService {
	// Create worker pool for processing transactions
	workerPool := worker.NewWorkerPool(5, 100, logger)

	service := &TransactionService{
		transactionRepo: transactionRepo,
		balanceRepo:     balanceRepo,
		auditRepo:       auditRepo,
		workerPool:      workerPool,
		logger:          logger,
	}

	// Start worker pool
	go workerPool.Start(context.Background())

	return service
}

func (s *TransactionService) CreateTransaction(ctx context.Context, req *models.CreateTransactionRequest) (*models.Transaction, error) {
	// Create transaction
	transaction := &models.Transaction{
		FromUserID:  req.FromUserID,
		ToUserID:    req.ToUserID,
		Amount:      req.Amount,
		Type:        req.Type,
		Status:      models.TransactionStatusPending,
		Description: req.Description,
	}

	// Validate transaction
	if err := transaction.Validate(); err != nil {
		return nil, fmt.Errorf("invalid transaction: %w", err)
	}

	// Save transaction to database
	if err := s.transactionRepo.Create(ctx, transaction); err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	// Create audit log
	auditLog := models.CreateAuditLog(
		models.EntityTypeTransaction,
		transaction.ID,
		models.ActionCreate,
		map[string]interface{}{
			"amount": transaction.Amount,
			"type":   transaction.Type,
			"status": transaction.Status,
		},
		nil,
	)
	if err := s.auditRepo.Create(ctx, auditLog); err != nil {
		s.logger.Warn().Err(err).Msg("Failed to create audit log")
	}

	// Submit to worker pool for processing
	job := &worker.TransactionJob{
		ID:              fmt.Sprintf("tx_%d", transaction.ID),
		Transaction:     transaction,
		TransactionRepo: s.transactionRepo,
		BalanceRepo:     s.balanceRepo,
		AuditRepo:       s.auditRepo,
		Logger:          s.logger,
	}

	if err := s.workerPool.Submit(job); err != nil {
		s.logger.Error().Err(err).Msg("Failed to submit transaction to worker pool")
		// Transaction is still created but not processed
	}

	s.logger.Info().
		Int64("transaction_id", transaction.ID).
		Str("type", string(transaction.Type)).
		Int64("amount", transaction.Amount).
		Msg("Transaction created and submitted for processing")

	return transaction, nil
}

func (s *TransactionService) GetTransaction(ctx context.Context, id int64) (*models.Transaction, error) {
	transaction, err := s.transactionRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction: %w", err)
	}
	return transaction, nil
}

func (s *TransactionService) GetTransactionHistory(ctx context.Context, req *models.TransactionHistoryRequest) ([]*models.Transaction, error) {
	// Set default values
	if req.Limit <= 0 {
		req.Limit = 50
	}
	if req.Limit > 100 {
		req.Limit = 100
	}

	transactions, err := s.transactionRepo.GetHistory(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction history: %w", err)
	}

	return transactions, nil
}

func (s *TransactionService) GetTransactionsByUserID(ctx context.Context, userID int64, limit, offset int) ([]*models.Transaction, error) {
	transactions, err := s.transactionRepo.GetByUserID(ctx, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get transactions by user ID: %w", err)
	}

	return transactions, nil
}

func (s *TransactionService) Credit(ctx context.Context, userID int64, amount int64, description string) (*models.Transaction, error) {
	if amount <= 0 {
		return nil, fmt.Errorf("amount must be greater than 0")
	}

	req := &models.CreateTransactionRequest{
		ToUserID:    &userID,
		Amount:      amount,
		Type:        models.TransactionTypeCredit,
		Description: description,
	}

	return s.CreateTransaction(ctx, req)
}

func (s *TransactionService) Debit(ctx context.Context, userID int64, amount int64, description string) (*models.Transaction, error) {
	if amount <= 0 {
		return nil, fmt.Errorf("amount must be greater than 0")
	}

	req := &models.CreateTransactionRequest{
		FromUserID:  &userID,
		Amount:      amount,
		Type:        models.TransactionTypeDebit,
		Description: description,
	}

	return s.CreateTransaction(ctx, req)
}

func (s *TransactionService) Transfer(ctx context.Context, fromUserID, toUserID int64, amount int64, description string) (*models.Transaction, error) {
	if amount <= 0 {
		return nil, fmt.Errorf("amount must be greater than 0")
	}

	if fromUserID == toUserID {
		return nil, fmt.Errorf("cannot transfer to the same user")
	}

	req := &models.CreateTransactionRequest{
		FromUserID:  &fromUserID,
		ToUserID:    &toUserID,
		Amount:      amount,
		Type:        models.TransactionTypeTransfer,
		Description: description,
	}

	return s.CreateTransaction(ctx, req)
}

func (s *TransactionService) CancelTransaction(ctx context.Context, id int64) error {
	transaction, err := s.transactionRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("failed to get transaction: %w", err)
	}

	if !transaction.CanBeCancelled() {
		return fmt.Errorf("transaction cannot be cancelled")
	}

	transaction.Status = models.TransactionStatusCancelled
	if err := s.transactionRepo.Update(ctx, transaction); err != nil {
		return fmt.Errorf("failed to cancel transaction: %w", err)
	}

	// Create audit log
	auditLog := models.CreateAuditLog(
		models.EntityTypeTransaction,
		transaction.ID,
		models.ActionUpdate,
		map[string]interface{}{
			"old_status": models.TransactionStatusPending,
			"new_status": models.TransactionStatusCancelled,
			"action":     "cancel",
		},
		nil,
	)
	if err := s.auditRepo.Create(ctx, auditLog); err != nil {
		s.logger.Warn().Err(err).Msg("Failed to create audit log")
	}

	s.logger.Info().
		Int64("transaction_id", transaction.ID).
		Msg("Transaction cancelled")

	return nil
}

func (s *TransactionService) GetWorkerStats() worker.WorkerStats {
	return s.workerPool.GetStats()
}

func (s *TransactionService) Shutdown() {
	s.workerPool.Stop()
}
