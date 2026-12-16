package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// FixedDepositCustodyFee is one calendar month's custody fee billed against
// a fixed deposit, worked out under its bank's own CustodyFeeBasis/Rate —
// the mirror of FixedDepositAccrual, but for the fee owed to the custodian
// rather than the profit owed by it. Billing (CALCULATED, raised as a
// payable) and paying (PAID, cash actually sent to the bank) are two
// separate steps — see AccrueFixedDepositSchedule for billing and
// handlers/custodyFees.go for paying.
type FixedDepositCustodyFee struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	FixedDepositID uuid.UUID `gorm:"type:uuid;not null;index" json:"fixed_deposit_id"`

	PeriodStart time.Time `gorm:"type:date;not null" json:"period_start"`
	PeriodEnd   time.Time `gorm:"type:date;not null;index" json:"period_end"`

	// Basis/rates this fee was actually struck under — captured at billing
	// time so a later change to the bank's own formula never silently
	// restates a month that already posted.
	Basis          string          `gorm:"size:20;not null" json:"basis"`
	RatePct        decimal.Decimal `gorm:"type:numeric(8,4);not null" json:"rate_pct"`
	ExciseDutyPct  decimal.Decimal `gorm:"type:numeric(8,4);not null;default:0" json:"excise_duty_pct"`
	VATPct         decimal.Decimal `gorm:"type:numeric(8,4);not null;default:0" json:"vat_pct"`

	BaseFee    decimal.Decimal `gorm:"type:numeric(24,2);not null" json:"base_fee"`
	ExciseDuty decimal.Decimal `gorm:"type:numeric(24,2);not null;default:0" json:"excise_duty"`
	VAT        decimal.Decimal `gorm:"type:numeric(24,2);not null;default:0" json:"vat"`
	TotalFee   decimal.Decimal `gorm:"type:numeric(24,2);not null" json:"total_fee"`

	Status string `gorm:"size:20;not null;default:'CALCULATED'" json:"status"` // CALCULATED, PAID

	// JournalEntryID is the billing entry (Dr Custody Fee Expense / Cr
	// Custody Fee Payable), posted the moment this row is created.
	JournalEntryID *uuid.UUID `gorm:"type:uuid;index" json:"journal_entry_id"`
	// PaidJournalEntryID is the settlement entry (Dr Custody Fee Payable /
	// Cr custody cash), set once this fee is actually paid to the bank.
	PaidJournalEntryID *uuid.UUID `gorm:"type:uuid;index" json:"paid_journal_entry_id"`

	FixedDeposit FixedDeposit `gorm:"foreignKey:FixedDepositID;references:ID" json:"fixed_deposit,omitempty"`

	CreatedAt time.Time `json:"created_at"`
}
