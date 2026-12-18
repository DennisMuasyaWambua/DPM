package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// Custody fee bases a bank's own billing formula can be struck on — see
// Bank.CustodyFeeBasis. PRINCIPAL is the twelfth-of-an-annual-rate shape
// (e.g. Absa: 0.1%/12 of principal, every month held); PROFIT is a straight
// percentage of whatever that month's own gross profit came to (e.g. BOA:
// 1% of profit earned).
const (
	CustodyFeeBasisPrincipal = "PRINCIPAL"
	CustodyFeeBasisProfit    = "PROFIT"
)

type Bank struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	BankCode    string    `gorm:"size:30;not null;uniqueIndex" json:"bank_code"`
	Name        string    `gorm:"size:150;not null" json:"name"`
	BranchName  string    `gorm:"size:100" json:"branch_name"`
	SwiftCode   string    `gorm:"size:20" json:"swift_code"`
	CountryCode string    `gorm:"size:2;not null;default:'KE'" json:"country_code"`
	Address     string    `gorm:"type:text" json:"address"`
	Email       string    `gorm:"size:150" json:"email"`
	Phone       string    `gorm:"size:30" json:"phone"`
	Status      string    `gorm:"size:20;not null;default:'ACTIVE'" json:"status"`

	// Custody fee billing formula for fixed deposits held at this bank. Every
	// bank's fee is worked out the same way — a base fee, then excise duty on
	// that base, then VAT on the base-plus-excise — but the bank decides what
	// goes into each step:
	//
	//   base fee = CustodyFeeBasis == PRINCIPAL
	//                ? principal × CustodyFeeRatePct% ÷ 12   (a twelfth of an
	//                  annual rate, charged every month the deposit is held)
	//                : month's gross profit × CustodyFeeRatePct%
	//   excise   = base fee × CustodyFeeExciseDutyPct%
	//   VAT      = (base fee + excise) × CustodyFeeVATPct%
	//   total    = base fee + excise + VAT
	//
	// Absa: PRINCIPAL, 0.1, 20, 16. BOA: PROFIT, 1, 0, 0 (no gross-up — what
	// it pays over is already final). A bank with no fee at all is RatePct 0.
	CustodyFeeBasis         string          `gorm:"size:20;not null;default:'PRINCIPAL'" json:"custody_fee_basis"`
	CustodyFeeRatePct       decimal.Decimal `gorm:"type:numeric(8,4);not null;default:0" json:"custody_fee_rate_pct"`
	CustodyFeeExciseDutyPct decimal.Decimal `gorm:"type:numeric(8,4);not null;default:0" json:"custody_fee_excise_duty_pct"`
	CustodyFeeVATPct        decimal.Decimal `gorm:"type:numeric(8,4);not null;default:0" json:"custody_fee_vat_pct"`

	// WHTRatePct is the withholding tax the bank deducts at source from each
	// month's gross profit before crediting it, e.g. Kenya's 15% on Wakala/
	// fixed-deposit profit. Zero means no WHT is withheld. A bank with no
	// rate configured accrues its full gross profit, unchanged from before
	// this field existed.
	WHTRatePct decimal.Decimal `gorm:"type:numeric(8,4);not null;default:0" json:"wht_rate_pct"`

	FixedDeposits []FixedDeposit `gorm:"foreignKey:BankID" json:"fixed_deposits,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}