package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// FixedDepositAccrual's FixedDepositID+PeriodEnd carry a composite unique
// index (idx_accrual_deposit_period): a fixed deposit is billed at most one
// accrual row per calendar month, by construction (see
// AccrueFixedDepositSchedule), and this is the database's own backstop
// against ever double-posting the same month — the application-level check
// (does a row already exist for this period?) is a TOCTOU race under
// concurrent requests; this constraint is what actually can't be beaten.
type FixedDepositAccrual struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	FixedDepositID uuid.UUID `gorm:"type:uuid;not null;index;uniqueIndex:idx_accrual_deposit_period" json:"fixed_deposit_id"`

	AccrualDate time.Time `gorm:"type:date;not null;index" json:"accrual_date"`
	PeriodStart time.Time `gorm:"type:date;not null" json:"period_start"`
	PeriodEnd   time.Time `gorm:"type:date;not null;uniqueIndex:idx_accrual_deposit_period" json:"period_end"`

	OpeningPrincipal decimal.Decimal `gorm:"type:numeric(24,2);not null" json:"opening_principal"`
	AnnualRate       decimal.Decimal `gorm:"type:numeric(12,8);not null" json:"annual_rate"`
	DayCount         int             `gorm:"not null" json:"day_count"`
	DayCountBasis    string          `gorm:"size:20;not null" json:"day_count_basis"`

	AccruedProfit decimal.Decimal `gorm:"type:numeric(24,2);not null" json:"accrued_profit"`
	CumulativeProfit decimal.Decimal `gorm:"type:numeric(24,2);not null" json:"cumulative_profit"`

	// WHT withheld at source on AccruedProfit (see Bank.WHTRatePct), and
	// what's left after it — the amount actually receivable and booked to
	// Accrued Income. Zero WHT for a bank with no rate configured.
	WHTRatePct     decimal.Decimal `gorm:"type:numeric(8,4);not null;default:0" json:"wht_rate_pct"`
	WHTAmount      decimal.Decimal `gorm:"type:numeric(24,2);not null;default:0" json:"wht_amount"`
	NetOfWHTProfit decimal.Decimal `gorm:"type:numeric(24,2);not null;default:0" json:"net_of_wht_profit"`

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