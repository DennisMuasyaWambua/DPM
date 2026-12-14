package models

import (
	"time"

	"DiscretionaryPortfolioManagementBackend/helpers"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// PortfolioCharge represents a fee, charge, or tax configured against a
// client's portfolio (e.g. management fee, custody fee, withholding tax).
type PortfolioCharge struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	PortfolioID uuid.UUID `gorm:"type:uuid;not null;index" json:"portfolio_id"`

	ChargeType  helpers.ChargeType `gorm:"size:20;not null;index" json:"charge_type"` // FEE, CHARGE, TAX
	Name        string             `gorm:"size:150;not null" json:"name"`
	Description string             `gorm:"type:text" json:"description"`

	CalculationMethod helpers.ChargeCalculationMethod `gorm:"size:20;not null" json:"calculation_method"` // FIXED, PERCENTAGE
	// Rate is a percentage (e.g. 1.5 for 1.5%), used when CalculationMethod is PERCENTAGE.
	Rate decimal.Decimal `gorm:"type:numeric(8,4);not null;default:0" json:"rate"`
	// Amount is a flat amount in Currency, used when CalculationMethod is FIXED.
	Amount   decimal.Decimal `gorm:"type:numeric(24,2);not null;default:0" json:"amount"`
	Currency string          `gorm:"size:3;not null;default:'USD'" json:"currency"`

	Frequency helpers.ChargeFrequency `gorm:"size:20;not null;default:'MONTHLY'" json:"frequency"`

	EffectiveDate time.Time  `gorm:"type:date;not null" json:"effective_date"`
	EndDate       *time.Time `gorm:"type:date" json:"end_date"`

	Status helpers.ChargeStatus `gorm:"size:20;not null;default:'ACTIVE';index" json:"status"`

	Portfolio Portfolio `gorm:"foreignKey:PortfolioID;references:ID" json:"portfolio,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
