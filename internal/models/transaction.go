package models

import (
	"database/sql/driver"
	"errors"
	"time"
)

type TransactionType string

const (
	TransactionTypeCredit   TransactionType = "credit"
	TransactionTypeDebit    TransactionType = "debit"
	TransactionTypeTransfer TransactionType = "transfer"
)

func (t TransactionType) String() string {
	return string(t)
}

func (t *TransactionType) Scan(value interface{}) error {
	if value == nil {
		return errors.New("cannot scan nil TransactionType")
	}

	switch v := value.(type) {
	case string:
		*t = TransactionType(v)
	case []byte:
		*t = TransactionType(v)
	default:
		return errors.New("cannot scan TransactionType")
	}
	return nil
}

func (t TransactionType) Value() (driver.Value, error) {
	return string(t), nil
}

type TransactionStatus string

const (
	TransactionStatusPending   TransactionStatus = "pending"
	TransactionStatusCompleted TransactionStatus = "completed"
	TransactionStatusFailed    TransactionStatus = "failed"
	TransactionStatusCancelled TransactionStatus = "cancelled"
)

func (s TransactionStatus) String() string {
	return string(s)
}

func (s *TransactionStatus) Scan(value interface{}) error {
	if value == nil {
		return errors.New("cannot scan nil TransactionStatus")
	}

	switch v := value.(type) {
	case string:
		*s = TransactionStatus(v)
	case []byte:
		*s = TransactionStatus(v)
	default:
		return errors.New("cannot scan TransactionStatus")
	}
	return nil
}

func (s TransactionStatus) Value() (driver.Value, error) {
	return string(s), nil
}

type Transaction struct {
	ID          int64             `json:"id" db:"id"`
	FromUserID  *int64            `json:"from_user_id" db:"from_user_id"`
	ToUserID    *int64            `json:"to_user_id" db:"to_user_id"`
	Amount      int64             `json:"amount" db:"amount"` // Amount in cents
	Type        TransactionType   `json:"type" db:"type"`
	Status      TransactionStatus `json:"status" db:"status"`
	Description string            `json:"description" db:"description"`
	CreatedAt   time.Time         `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at" db:"updated_at"`
}

type CreateTransactionRequest struct {
	FromUserID  *int64          `json:"from_user_id,omitempty"`
	ToUserID    *int64          `json:"to_user_id,omitempty"`
	Amount      int64           `json:"amount" validate:"required,gt=0"`
	Type        TransactionType `json:"type" validate:"required,oneof=credit debit transfer"`
	Description string          `json:"description"`
}

type TransferRequest struct {
	ToUserID    int64  `json:"to_user_id" validate:"required"`
	Amount      int64  `json:"amount" validate:"required,gt=0"`
	Description string `json:"description"`
}

type TransactionHistoryRequest struct {
	UserID    *int64             `json:"user_id,omitempty"`
	Type      *TransactionType   `json:"type,omitempty"`
	Status    *TransactionStatus `json:"status,omitempty"`
	StartDate *time.Time         `json:"start_date,omitempty"`
	EndDate   *time.Time         `json:"end_date,omitempty"`
	Limit     int                `json:"limit" validate:"omitempty,min=1,max=100"`
	Offset    int                `json:"offset" validate:"omitempty,min=0"`
}

// Validate validates the transaction data
func (t *Transaction) Validate() error {
	if t.Amount <= 0 {
		return errors.New("amount must be greater than 0")
	}

	switch t.Type {
	case TransactionTypeCredit:
		if t.ToUserID == nil {
			return errors.New("to_user_id is required for credit transaction")
		}
		if t.FromUserID != nil {
			return errors.New("from_user_id should not be set for credit transaction")
		}
	case TransactionTypeDebit:
		if t.FromUserID == nil {
			return errors.New("from_user_id is required for debit transaction")
		}
		if t.ToUserID != nil {
			return errors.New("to_user_id should not be set for debit transaction")
		}
	case TransactionTypeTransfer:
		if t.FromUserID == nil || t.ToUserID == nil {
			return errors.New("both from_user_id and to_user_id are required for transfer transaction")
		}
		if *t.FromUserID == *t.ToUserID {
			return errors.New("cannot transfer to the same user")
		}
	default:
		return errors.New("invalid transaction type")
	}

	return nil
}

// IsCompleted checks if transaction is completed
func (t *Transaction) IsCompleted() bool {
	return t.Status == TransactionStatusCompleted
}

// IsPending checks if transaction is pending
func (t *Transaction) IsPending() bool {
	return t.Status == TransactionStatusPending
}

// IsFailed checks if transaction failed
func (t *Transaction) IsFailed() bool {
	return t.Status == TransactionStatusFailed
}

// CanBeCancelled checks if transaction can be cancelled
func (t *Transaction) CanBeCancelled() bool {
	return t.Status == TransactionStatusPending
}

// GetAmountInDollars returns amount in dollars
func (t *Transaction) GetAmountInDollars() float64 {
	return float64(t.Amount) / 100.0
}

// SetAmountFromDollars sets amount from dollars
func (t *Transaction) SetAmountFromDollars(amount float64) {
	t.Amount = int64(amount * 100)
}
