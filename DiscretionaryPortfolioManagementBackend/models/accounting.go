package models

import (
	"time"

	"DiscretionaryPortfolioManagementBackend/helpers"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type AccountingPeriod struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name      string    `gorm:"size:30;not null;uniqueIndex" json:"name"` // e.g. 2026-12
	StartDate time.Time `gorm:"type:date;not null" json:"start_date"`
	EndDate   time.Time `gorm:"type:date;not null" json:"end_date"`
	Status    string    `gorm:"size:20;not null;default:'OPEN'" json:"status"` // OPEN, CLOSED

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type JournalEntry struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	EntryNumber string    `gorm:"size:60;not null;uniqueIndex" json:"entry_number"`

	PortfolioID *uuid.UUID `gorm:"type:uuid;index" json:"portfolio_id"`
	PeriodID    uuid.UUID  `gorm:"type:uuid;not null;index" json:"period_id"`

	EntryDate   time.Time `gorm:"type:date;not null;index" json:"entry_date"`
	Description string    `gorm:"type:text;not null" json:"description"`
	SourceType  string    `gorm:"size:40;not null" json:"source_type"` // FIXED_DEPOSIT, ACCRUAL, OPENING_BALANCE
	SourceID    *uuid.UUID `gorm:"type:uuid;index" json:"source_id"`

	Status helpers.JournalStatus `gorm:"size:20;not null;default:'DRAFT';index" json:"status"`

	TotalDebit  decimal.Decimal `gorm:"type:numeric(24,2);not null;default:0" json:"total_debit"`
	TotalCredit decimal.Decimal `gorm:"type:numeric(24,2);not null;default:0" json:"total_credit"`

	PostedAt *time.Time `json:"posted_at"`
	PostedBy *uuid.UUID `gorm:"type:uuid" json:"posted_by"`

	ReversalOfID *uuid.UUID `gorm:"type:uuid;index" json:"reversal_of_id"`

	Lines []JournalLine `gorm:"foreignKey:JournalEntryID" json:"lines,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type JournalLine struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	JournalEntryID uuid.UUID `gorm:"type:uuid;not null;index" json:"journal_entry_id"`
	AccountID     uuid.UUID `gorm:"type:uuid;not null;index" json:"account_id"`

	Description string          `gorm:"type:text" json:"description"`
	Debit       decimal.Decimal `gorm:"type:numeric(24,2);not null;default:0" json:"debit"`
	Credit      decimal.Decimal `gorm:"type:numeric(24,2);not null;default:0" json:"credit"`
	Currency    string          `gorm:"size:3;not null" json:"currency"`

	JournalEntry JournalEntry  `gorm:"foreignKey:JournalEntryID;references:ID" json:"-"`
	Account      ChartOfAccount `gorm:"foreignKey:AccountID;references:ID" json:"account,omitempty"`

	CreatedAt time.Time `json:"created_at"`
}