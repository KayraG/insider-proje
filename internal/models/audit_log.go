package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"
)

type EntityType string

const (
	EntityTypeUser        EntityType = "user"
	EntityTypeTransaction EntityType = "transaction"
	EntityTypeBalance     EntityType = "balance"
)

func (e EntityType) String() string {
	return string(e)
}

func (e *EntityType) Scan(value interface{}) error {
	if value == nil {
		return errors.New("cannot scan nil EntityType")
	}
	
	switch v := value.(type) {
	case string:
		*e = EntityType(v)
	case []byte:
		*e = EntityType(v)
	default:
		return errors.New("cannot scan EntityType")
	}
	return nil
}

func (e EntityType) Value() (driver.Value, error) {
	return string(e), nil
}

type Action string

const (
	ActionCreate Action = "create"
	ActionUpdate Action = "update"
	ActionDelete Action = "delete"
	ActionCredit Action = "credit"
	ActionDebit  Action = "debit"
	ActionTransfer Action = "transfer"
)

func (a Action) String() string {
	return string(a)
}

func (a *Action) Scan(value interface{}) error {
	if value == nil {
		return errors.New("cannot scan nil Action")
	}
	
	switch v := value.(type) {
	case string:
		*a = Action(v)
	case []byte:
		*a = Action(v)
	default:
		return errors.New("cannot scan Action")
	}
	return nil
}

func (a Action) Value() (driver.Value, error) {
	return string(a), nil
}

type AuditLog struct {
	ID         int64     `json:"id" db:"id"`
	EntityType EntityType `json:"entity_type" db:"entity_type"`
	EntityID   int64     `json:"entity_id" db:"entity_id"`
	Action     Action    `json:"action" db:"action"`
	Details    JSONB     `json:"details" db:"details"`
	UserID     *int64    `json:"user_id" db:"user_id"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// JSONB is a custom type for PostgreSQL JSONB
type JSONB map[string]interface{}

func (j JSONB) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("cannot scan JSONB")
	}
	
	return json.Unmarshal(bytes, j)
}

// CreateAuditLog creates a new audit log entry
func CreateAuditLog(entityType EntityType, entityID int64, action Action, details map[string]interface{}, userID *int64) *AuditLog {
	return &AuditLog{
		EntityType: entityType,
		EntityID:   entityID,
		Action:     action,
		Details:    JSONB(details),
		UserID:     userID,
		CreatedAt:  time.Now(),
	}
}
