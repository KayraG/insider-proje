package models

import (
	"sync"
	"time"
)

type Balance struct {
	UserID       int64     `json:"user_id" db:"user_id"`
	Amount       int64     `json:"amount" db:"amount"` // Amount in cents
	LastUpdatedAt time.Time `json:"last_updated_at" db:"last_updated_at"`
	mu           sync.RWMutex
}

type BalanceHistory struct {
	ID        int64     `json:"id" db:"id"`
	UserID    int64     `json:"user_id" db:"user_id"`
	Amount    int64     `json:"amount" db:"amount"`
	Change    int64     `json:"change" db:"change"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type BalanceAtTimeRequest struct {
	UserID int64     `json:"user_id" validate:"required"`
	AtTime time.Time `json:"at_time" validate:"required"`
}

// GetAmount returns the current balance amount (thread-safe)
func (b *Balance) GetAmount() int64 {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.Amount
}

// SetAmount sets the balance amount (thread-safe)
func (b *Balance) SetAmount(amount int64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.Amount = amount
	b.LastUpdatedAt = time.Now()
}

// AddAmount adds to the balance amount (thread-safe)
func (b *Balance) AddAmount(amount int64) int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.Amount += amount
	b.LastUpdatedAt = time.Now()
	return b.Amount
}

// SubtractAmount subtracts from the balance amount (thread-safe)
func (b *Balance) SubtractAmount(amount int64) (int64, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	
	if b.Amount < amount {
		return b.Amount, false // Insufficient funds
	}
	
	b.Amount -= amount
	b.LastUpdatedAt = time.Now()
	return b.Amount, true
}

// GetAmountInDollars returns amount in dollars
func (b *Balance) GetAmountInDollars() float64 {
	return float64(b.GetAmount()) / 100.0
}

// SetAmountFromDollars sets amount from dollars
func (b *Balance) SetAmountFromDollars(amount float64) {
	b.SetAmount(int64(amount * 100))
}

// HasSufficientFunds checks if balance has sufficient funds
func (b *Balance) HasSufficientFunds(amount int64) bool {
	return b.GetAmount() >= amount
}

// Clone creates a copy of the balance
func (b *Balance) Clone() *Balance {
	b.mu.RLock()
	defer b.mu.RUnlock()
	
	return &Balance{
		UserID:        b.UserID,
		Amount:        b.Amount,
		LastUpdatedAt: b.LastUpdatedAt,
	}
}
