package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type FixedDepositInstruction struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	FixedDepositID uuid.UUID `gorm:"type:uuid;not null;index" json:"fixed_deposit_id"`

	InstructionNumber string `gorm:"size:60;not null;uniqueIndex" json:"instruction_number"`
	InstructionType   string `gorm:"size:30;not null" json:"instruction_type"`
	// PLACE, RENEW, EARLY_WITHDRAWAL, MATURITY

	InstructionDate time.Time       `gorm:"type:date;not null" json:"instruction_date"`
	Amount          decimal.Decimal `gorm:"type:numeric(24,2);not null" json:"amount"`
	Currency        string          `gorm:"size:3;not null" json:"currency"`
	Beneficiary     string          `gorm:"size:150" json:"beneficiary"`
	BankAccountRef  string          `gorm:"size:100" json:"bank_account_ref"`
	Notes           string          `gorm:"type:text" json:"notes"`

	Status         string `gorm:"size:30;not null;default:'DRAFT';index" json:"status"`
	// DRAFT, SUBMITTED, APPROVED, SENT_TO_BANK, CONFIRMED, REJECTED, CANCELLED

	PreparedBy uuid.UUID `gorm:"type:uuid;not null" json:"prepared_by"`
	ApprovedBy *uuid.UUID `gorm:"type:uuid" json:"approved_by"`

	FixedDeposit FixedDeposit `gorm:"foreignKey:FixedDepositID;references:ID" json:"fixed_deposit,omitempty"`
	Confirmations []FixedDepositConfirmation `gorm:"foreignKey:InstructionID" json:"confirmations,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type FixedDepositConfirmation struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	InstructionID uuid.UUID `gorm:"type:uuid;not null;index" json:"instruction_id"`

	BankConfirmationRef string          `gorm:"size:100;not null" json:"bank_confirmation_ref"`
	ConfirmedAmount     decimal.Decimal `gorm:"type:numeric(24,2);not null" json:"confirmed_amount"`
	Currency            string          `gorm:"size:3;not null" json:"currency"`
	ConfirmedValueDate  time.Time       `gorm:"type:date;not null" json:"confirmed_value_date"`
	ConfirmedMaturityDate time.Time     `gorm:"type:date;not null" json:"confirmed_maturity_date"`
	ConfirmedProfitRate decimal.Decimal `gorm:"type:numeric(12,8);not null" json:"confirmed_profit_rate"`

	ConfirmationDate time.Time `gorm:"not null" json:"confirmation_date"`
	EvidenceDocumentID *uuid.UUID `gorm:"type:uuid" json:"evidence_document_id"`
	Notes string `gorm:"type:text" json:"notes"`

	Instruction FixedDepositInstruction `gorm:"foreignKey:InstructionID;references:ID" json:"instruction,omitempty"`

	CreatedAt time.Time `json:"created_at"`
}