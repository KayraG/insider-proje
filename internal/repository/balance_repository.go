package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"insider-project/internal/models"
)

type balanceRepository struct {
	db *sql.DB
}

func NewBalanceRepository(db *sql.DB) BalanceRepository {
	return &balanceRepository{db: db}
}

func (r *balanceRepository) Create(ctx context.Context, balance *models.Balance) error {
	query := `
		INSERT INTO balances (user_id, amount, last_updated_at)
		VALUES ($1, $2, NOW())
		ON CONFLICT (user_id) DO UPDATE SET
		amount = EXCLUDED.amount,
		last_updated_at = NOW()
	`
	
	_, err := r.db.ExecContext(ctx, query, balance.UserID, balance.Amount)
	if err != nil {
		return fmt.Errorf("failed to create/update balance: %w", err)
	}
	
	return nil
}

func (r *balanceRepository) GetByUserID(ctx context.Context, userID int64) (*models.Balance, error) {
	query := `
		SELECT user_id, amount, last_updated_at
		FROM balances WHERE user_id = $1
	`
	
	balance := &models.Balance{}
	err := r.db.QueryRowContext(ctx, query, userID).Scan(
		&balance.UserID, &balance.Amount, &balance.LastUpdatedAt,
	)
	
	if err != nil {
		if err == sql.ErrNoRows {
			// Return zero balance if user doesn't have a balance record
			return &models.Balance{
				UserID: userID,
				Amount: 0,
			}, nil
		}
		return nil, fmt.Errorf("failed to get balance: %w", err)
	}
	
	return balance, nil
}

func (r *balanceRepository) Update(ctx context.Context, balance *models.Balance) error {
	query := `
		UPDATE balances 
		SET amount = $2, last_updated_at = NOW()
		WHERE user_id = $1
	`
	
	result, err := r.db.ExecContext(ctx, query, balance.UserID, balance.Amount)
	if err != nil {
		return fmt.Errorf("failed to update balance: %w", err)
	}
	
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}
	
	if rowsAffected == 0 {
		// If no rows were affected, create a new balance record
		return r.Create(ctx, balance)
	}
	
	return nil
}

func (r *balanceRepository) GetHistory(ctx context.Context, userID int64, limit, offset int) ([]*models.BalanceHistory, error) {
	// For now, we'll create a simple history based on transactions
	// In a real implementation, you might want to store balance snapshots
	query := `
		WITH balance_changes AS (
			SELECT 
				created_at,
				CASE 
					WHEN to_user_id = $1 THEN amount
					WHEN from_user_id = $1 THEN -amount
					ELSE 0
				END as change
			FROM transactions
			WHERE (from_user_id = $1 OR to_user_id = $1)
			AND status = 'completed'
		),
		running_balance AS (
			SELECT 
				created_at,
				change,
				SUM(change) OVER (ORDER BY created_at) as amount
			FROM balance_changes
		)
		SELECT 
			ROW_NUMBER() OVER (ORDER BY created_at) as id,
			$1 as user_id,
			amount,
			change,
			created_at
		FROM running_balance
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`
	
	rows, err := r.db.QueryContext(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get balance history: %w", err)
	}
	defer rows.Close()
	
	var history []*models.BalanceHistory
	for rows.Next() {
		entry := &models.BalanceHistory{}
		err := rows.Scan(
			&entry.ID, &entry.UserID, &entry.Amount, &entry.Change, &entry.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan balance history: %w", err)
		}
		history = append(history, entry)
	}
	
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating balance history: %w", err)
	}
	
	return history, nil
}

func (r *balanceRepository) GetBalanceAtTime(ctx context.Context, userID int64, atTime time.Time) (*models.Balance, error) {
	query := `
		WITH balance_changes AS (
			SELECT 
				CASE 
					WHEN to_user_id = $1 THEN amount
					WHEN from_user_id = $1 THEN -amount
					ELSE 0
				END as change
			FROM transactions
			WHERE (from_user_id = $1 OR to_user_id = $1)
			AND status = 'completed'
			AND created_at <= $2
		)
		SELECT COALESCE(SUM(change), 0) as amount
		FROM balance_changes
	`
	
	var amount int64
	err := r.db.QueryRowContext(ctx, query, userID, atTime).Scan(&amount)
	if err != nil {
		return nil, fmt.Errorf("failed to get balance at time: %w", err)
	}
	
	return &models.Balance{
		UserID: userID,
		Amount: amount,
	}, nil
}

func (r *balanceRepository) CreateHistoryEntry(ctx context.Context, history *models.BalanceHistory) error {
	// This would typically insert into a separate balance_history table
	// For now, we'll skip this as we're calculating history on the fly
	return nil
}
