package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"insider-project/internal/models"
)

type transactionRepository struct {
	db *sql.DB
}

func NewTransactionRepository(db *sql.DB) TransactionRepository {
	return &transactionRepository{db: db}
}

func (r *transactionRepository) Create(ctx context.Context, transaction *models.Transaction) error {
	query := `
		INSERT INTO transactions (from_user_id, to_user_id, amount, type, status, description, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, NOW(), NOW())
		RETURNING id, created_at, updated_at
	`
	
	err := r.db.QueryRowContext(ctx, query,
		transaction.FromUserID, transaction.ToUserID, transaction.Amount,
		transaction.Type, transaction.Status, transaction.Description).
		Scan(&transaction.ID, &transaction.CreatedAt, &transaction.UpdatedAt)
	
	if err != nil {
		return fmt.Errorf("failed to create transaction: %w", err)
	}
	
	return nil
}

func (r *transactionRepository) GetByID(ctx context.Context, id int64) (*models.Transaction, error) {
	query := `
		SELECT id, from_user_id, to_user_id, amount, type, status, description, created_at, updated_at
		FROM transactions WHERE id = $1
	`
	
	transaction := &models.Transaction{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&transaction.ID, &transaction.FromUserID, &transaction.ToUserID,
		&transaction.Amount, &transaction.Type, &transaction.Status,
		&transaction.Description, &transaction.CreatedAt, &transaction.UpdatedAt,
	)
	
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("transaction not found")
		}
		return nil, fmt.Errorf("failed to get transaction: %w", err)
	}
	
	return transaction, nil
}

func (r *transactionRepository) Update(ctx context.Context, transaction *models.Transaction) error {
	query := `
		UPDATE transactions 
		SET from_user_id = $2, to_user_id = $3, amount = $4, type = $5, 
		    status = $6, description = $7, updated_at = NOW()
		WHERE id = $1
		RETURNING updated_at
	`
	
	err := r.db.QueryRowContext(ctx, query,
		transaction.ID, transaction.FromUserID, transaction.ToUserID,
		transaction.Amount, transaction.Type, transaction.Status,
		transaction.Description).
		Scan(&transaction.UpdatedAt)
	
	if err != nil {
		return fmt.Errorf("failed to update transaction: %w", err)
	}
	
	return nil
}

func (r *transactionRepository) GetHistory(ctx context.Context, req *models.TransactionHistoryRequest) ([]*models.Transaction, error) {
	var conditions []string
	var args []interface{}
	argIndex := 1
	
	baseQuery := `
		SELECT id, from_user_id, to_user_id, amount, type, status, description, created_at, updated_at
		FROM transactions
	`
	
	if req.UserID != nil {
		conditions = append(conditions, fmt.Sprintf("(from_user_id = $%d OR to_user_id = $%d)", argIndex, argIndex))
		args = append(args, *req.UserID)
		argIndex++
	}
	
	if req.Type != nil {
		conditions = append(conditions, fmt.Sprintf("type = $%d", argIndex))
		args = append(args, *req.Type)
		argIndex++
	}
	
	if req.Status != nil {
		conditions = append(conditions, fmt.Sprintf("status = $%d", argIndex))
		args = append(args, *req.Status)
		argIndex++
	}
	
	if req.StartDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d", argIndex))
		args = append(args, *req.StartDate)
		argIndex++
	}
	
	if req.EndDate != nil {
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d", argIndex))
		args = append(args, *req.EndDate)
		argIndex++
	}
	
	if len(conditions) > 0 {
		baseQuery += " WHERE " + strings.Join(conditions, " AND ")
	}
	
	baseQuery += " ORDER BY created_at DESC"
	
	if req.Limit > 0 {
		baseQuery += fmt.Sprintf(" LIMIT $%d", argIndex)
		args = append(args, req.Limit)
		argIndex++
	}
	
	if req.Offset > 0 {
		baseQuery += fmt.Sprintf(" OFFSET $%d", argIndex)
		args = append(args, req.Offset)
	}
	
	rows, err := r.db.QueryContext(ctx, baseQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction history: %w", err)
	}
	defer rows.Close()
	
	var transactions []*models.Transaction
	for rows.Next() {
		transaction := &models.Transaction{}
		err := rows.Scan(
			&transaction.ID, &transaction.FromUserID, &transaction.ToUserID,
			&transaction.Amount, &transaction.Type, &transaction.Status,
			&transaction.Description, &transaction.CreatedAt, &transaction.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan transaction: %w", err)
		}
		transactions = append(transactions, transaction)
	}
	
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating transactions: %w", err)
	}
	
	return transactions, nil
}

func (r *transactionRepository) GetByUserID(ctx context.Context, userID int64, limit, offset int) ([]*models.Transaction, error) {
	query := `
		SELECT id, from_user_id, to_user_id, amount, type, status, description, created_at, updated_at
		FROM transactions
		WHERE from_user_id = $1 OR to_user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`
	
	rows, err := r.db.QueryContext(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get transactions by user ID: %w", err)
	}
	defer rows.Close()
	
	var transactions []*models.Transaction
	for rows.Next() {
		transaction := &models.Transaction{}
		err := rows.Scan(
			&transaction.ID, &transaction.FromUserID, &transaction.ToUserID,
			&transaction.Amount, &transaction.Type, &transaction.Status,
			&transaction.Description, &transaction.CreatedAt, &transaction.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan transaction: %w", err)
		}
		transactions = append(transactions, transaction)
	}
	
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating transactions: %w", err)
	}
	
	return transactions, nil
}

func (r *transactionRepository) GetPendingTransactions(ctx context.Context) ([]*models.Transaction, error) {
	query := `
		SELECT id, from_user_id, to_user_id, amount, type, status, description, created_at, updated_at
		FROM transactions
		WHERE status = 'pending'
		ORDER BY created_at ASC
	`
	
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get pending transactions: %w", err)
	}
	defer rows.Close()
	
	var transactions []*models.Transaction
	for rows.Next() {
		transaction := &models.Transaction{}
		err := rows.Scan(
			&transaction.ID, &transaction.FromUserID, &transaction.ToUserID,
			&transaction.Amount, &transaction.Type, &transaction.Status,
			&transaction.Description, &transaction.CreatedAt, &transaction.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan transaction: %w", err)
		}
		transactions = append(transactions, transaction)
	}
	
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating transactions: %w", err)
	}
	
	return transactions, nil
}

func (r *transactionRepository) CountByUserID(ctx context.Context, userID int64) (int64, error) {
	query := `
		SELECT COUNT(*) FROM transactions
		WHERE from_user_id = $1 OR to_user_id = $1
	`
	
	var count int64
	err := r.db.QueryRowContext(ctx, query, userID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count transactions by user ID: %w", err)
	}
	
	return count, nil
}
