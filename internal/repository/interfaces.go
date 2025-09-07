package repository

import (
	"context"
	"time"
	"insider-project/internal/models"
)

type UserRepository interface {
	Create(ctx context.Context, user *models.User) error
	GetByID(ctx context.Context, id int64) (*models.User, error)
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	GetByUsername(ctx context.Context, username string) (*models.User, error)
	Update(ctx context.Context, user *models.User) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, limit, offset int) ([]*models.User, error)
	Count(ctx context.Context) (int64, error)
}

type TransactionRepository interface {
	Create(ctx context.Context, transaction *models.Transaction) error
	GetByID(ctx context.Context, id int64) (*models.Transaction, error)
	Update(ctx context.Context, transaction *models.Transaction) error
	GetHistory(ctx context.Context, req *models.TransactionHistoryRequest) ([]*models.Transaction, error)
	GetByUserID(ctx context.Context, userID int64, limit, offset int) ([]*models.Transaction, error)
	GetPendingTransactions(ctx context.Context) ([]*models.Transaction, error)
	CountByUserID(ctx context.Context, userID int64) (int64, error)
}

type BalanceRepository interface {
	Create(ctx context.Context, balance *models.Balance) error
	GetByUserID(ctx context.Context, userID int64) (*models.Balance, error)
	Update(ctx context.Context, balance *models.Balance) error
	GetHistory(ctx context.Context, userID int64, limit, offset int) ([]*models.BalanceHistory, error)
	GetBalanceAtTime(ctx context.Context, userID int64, atTime time.Time) (*models.Balance, error)
	CreateHistoryEntry(ctx context.Context, history *models.BalanceHistory) error
}

type AuditLogRepository interface {
	Create(ctx context.Context, log *models.AuditLog) error
	GetByEntity(ctx context.Context, entityType models.EntityType, entityID int64) ([]*models.AuditLog, error)
	GetByUserID(ctx context.Context, userID int64, limit, offset int) ([]*models.AuditLog, error)
	GetByDateRange(ctx context.Context, startDate, endDate time.Time) ([]*models.AuditLog, error)
}
