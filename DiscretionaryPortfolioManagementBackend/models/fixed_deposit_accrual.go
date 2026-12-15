package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type FixedDepositAccrual struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	FixedDepositID uuid.UUID `gorm:"type:uuid;not null;index" json:"fixed_deposit_id"`

	AccrualDate time.Time `gorm:"type:date;not null;index" json:"accrual_date"`
	PeriodStart time.Time `gorm:"type:date;not null" json:"period_start"`
	PeriodEnd   time.Time `gorm:"type:date;not null" json:"period_end"`

	OpeningPrincipal decimal.Decimal `gorm:"type:numeric(24,2);not null" json:"opening_principal"`
	AnnualRate       decimal.Decimal `gorm:"type:numeric(12,8);not null" json:"annual_rate"`
	DayCount         int             `gorm:"not null" json:"day_count"`
	DayCountBasis    string          `gorm:"size:20;not null" json:"day_count_basis"`

	AccruedProfit decimal.Decimal `gorm:"type:numeric(24,2);not null" json:"accrued_profit"`
	CumulativeProfit decimal.Decimal `gorm:"type:numeric(24,2);not null" json:"cumulative_profit"`

	Status string `gorm:"size:20;not null;default:'CALCULATED'" json:"status"`
	// CALCULATED, POSTED, REVERSED

	JournalEntryID *uuid.UUID `gorm:"type:uuid;index" json:"journal_entry_id"`

	// PayoutTransactionID is set when this accrual is swept into a payout
	// (status moves to POSTED) — it points at the FixedDepositTransaction
	// that cleared it, so a payout can be traced back to the exact accrual
	// rows it paid out.
	PayoutTransactionID *uuid.UUID `gorm:"type:uuid;index" json:"payout_transaction_id"`

	FixedDeposit FixedDeposit `gorm:"foreignKey:FixedDepositID;references:ID" json:"fixed_deposit,omitempty"`

	CreatedAt time.Time `json:"created_at"`
}

type FixedDepositRateHistory struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	FixedDepositID uuid.UUID `gorm:"type:uuid;not null;index" json:"fixed_deposit_id"`

	PreviousRate *decimal.Decimal `gorm:"type:numeric(12,8)" json:"previous_rate"`
	NewRate      decimal.Decimal  `gorm:"type:numeric(12,8);not null" json:"new_rate"`
	EffectiveDate time.Time       `gorm:"type:date;not null" json:"effective_date"`
	Reason        string          `gorm:"type:text" json:"reason"`
	ApprovedBy    *uuid.UUID      `gorm:"type:uuid" json:"approved_by"`

	CreatedAt time.Time `json:"created_at"`
}