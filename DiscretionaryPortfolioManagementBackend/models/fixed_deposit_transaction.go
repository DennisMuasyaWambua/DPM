package models

import (
	"time"

	"DiscretionaryPortfolioManagementBackend/helpers"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type FixedDepositTransaction struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	FixedDepositID uuid.UUID `gorm:"type:uuid;not null;index" json:"fixed_deposit_id"`

	TransactionRef  string `gorm:"size:60;not null;uniqueIndex" json:"transaction_ref"`
	TransactionType helpers.DepositTransactionType `gorm:"size:30;not null;index" json:"transaction_type"`

	TransactionDate time.Time       `gorm:"type:date;not null;index" json:"transaction_date"`
	ValueDate       time.Time       `gorm:"type:date;not null" json:"value_date"`
	Amount          decimal.Decimal `gorm:"type:numeric(24,2);not null" json:"amount"`
	Currency        string          `gorm:"size:3;not null" json:"currency"`

	Description string `gorm:"type:text" json:"description"`
	ExternalRef string `gorm:"size:100" json:"external_ref"`

	Status string `gorm:"size:20;not null;default:'PENDING';index" json:"status"`
	// PENDING, POSTED, REVERSED

	JournalEntryID *uuid.UUID `gorm:"type:uuid;index" json:"journal_entry_id"`
	ReversalOfID   *uuid.UUID `gorm:"type:uuid;index" json:"reversal_of_id"`

	FixedDeposit FixedDeposit `gorm:"foreignKey:FixedDepositID;references:ID" json:"fixed_deposit,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}	