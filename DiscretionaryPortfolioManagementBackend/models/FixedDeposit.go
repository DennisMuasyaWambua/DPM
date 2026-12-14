package models

import (
	"time"

	"DiscretionaryPortfolioManagementBackend/helpers"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type FixedDeposit struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	PortfolioID  uuid.UUID `gorm:"type:uuid;not null;index" json:"portfolio_id"`
	BankID       uuid.UUID `gorm:"type:uuid;not null;index" json:"bank_id"`

	DepositNumber string `gorm:"size:60;not null;uniqueIndex" json:"deposit_number"`
	BankReference string `gorm:"size:100;index" json:"bank_reference"`

	// Placement details
	Currency       string          `gorm:"size:3;not null;default:'KES'" json:"currency"`
	PrincipalAmount decimal.Decimal `gorm:"type:numeric(24,2);not null" json:"principal_amount"`
	ProfitRate      decimal.Decimal `gorm:"type:numeric(12,8);not null" json:"profit_rate"`
	ProfitBasis     string          `gorm:"size:30;not null" json:"profit_basis"` // ACT_365, ACT_360, 30_360
	ProfitMethod    string          `gorm:"size:30;not null" json:"profit_method"` // SIMPLE, COMPOUND, CONTRACTUAL

	// Product / compliance classification
	ProductStructure string `gorm:"size:50" json:"product_structure"` // e.g. conventional deposit or approved Islamic structure
	ShariahApprovalRef string `gorm:"size:100" json:"shariah_approval_ref"`

	// Dates
	PlacementDate time.Time  `gorm:"type:date;not null" json:"placement_date"`
	MaturityDate  time.Time  `gorm:"type:date;not null;index" json:"maturity_date"`

	// Contractual amounts
	ExpectedProfit decimal.Decimal `gorm:"type:numeric(24,2);not null;default:0" json:"expected_profit"`
	ExpectedMaturityAmount decimal.Decimal `gorm:"type:numeric(24,2);not null" json:"expected_maturity_amount"`
	ActualProfit   *decimal.Decimal `gorm:"type:numeric(24,2)" json:"actual_profit"`

	// Profit-split percentages (0-100, must sum to 100) for this specific
	// deposit. Defaults to the owning portfolio's split when not set.
	ClientSharePercentage decimal.Decimal `gorm:"type:numeric(5,2);not null;default:100" json:"client_share_percentage"`
	SIBKSharePercentage   decimal.Decimal `gorm:"type:numeric(5,2);not null;default:0" json:"sibk_share_percentage"`

	// Operational details
	AutoRenewal    bool   `gorm:"not null;default:false" json:"auto_renewal"`
	MaturityInstruction string `gorm:"size:30;not null;default:'PAY_TO_CASH'" json:"maturity_instruction"`
	// PAY_TO_CASH, RENEW_PRINCIPAL, RENEW_PRINCIPAL_AND_PROFIT

	Status       helpers.RecordStatus `gorm:"size:20;not null;default:'PENDING';index" json:"status"`
	ApprovalStatus helpers.ApprovalStatus `gorm:"size:20;not null;default:'PENDING'" json:"approval_status"`

	// Opening balance import tracking: set when this deposit was bulk-loaded
	// from a historical opening-balances spreadsheet rather than placed
	// through the normal create-fixed-deposit flow.
	IsOpeningBalance       bool       `gorm:"not null;default:false;index" json:"is_opening_balance"`
	OpeningBalanceImportID *uuid.UUID `gorm:"type:uuid;index" json:"opening_balance_import_id"`

	Portfolio   Portfolio `gorm:"foreignKey:PortfolioID;references:ID" json:"portfolio,omitempty"`
	Bank        Bank      `gorm:"foreignKey:BankID;references:ID" json:"bank,omitempty"`

	Instructions []FixedDepositInstruction `gorm:"foreignKey:FixedDepositID" json:"instructions,omitempty"`
	Accruals     []FixedDepositAccrual     `gorm:"foreignKey:FixedDepositID" json:"accruals,omitempty"`
	Transactions []FixedDepositTransaction `gorm:"foreignKey:FixedDepositID" json:"transactions,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}