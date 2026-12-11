package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
    "gorm.io/gorm"								
)

type Instrument struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`

	InstrumentCode string `gorm:"size:50;not null;uniqueIndex" json:"instrument_code"`
	ISIN           string `gorm:"size:12;index" json:"isin"`
	Name           string `gorm:"size:200;not null" json:"name"`

	InstrumentType string `gorm:"size:30;not null;index" json:"instrument_type"`

	IssuerID     *uuid.UUID `gorm:"type:uuid;index" json:"issuer_id"`
	Currency     string     `gorm:"size:3;not null" json:"currency"`
	IssueDate    *time.Time `gorm:"type:date" json:"issue_date"`
	MaturityDate *time.Time `gorm:"type:date" json:"maturity_date"`

	Status string `gorm:"size:20;not null;default:'ACTIVE'" json:"status"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type InvestmentPosition struct {
    ID uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`

    // Relationships
    PortfolioID uuid.UUID `gorm:"type:uuid;not null;index" json:"portfolio_id"`
    InstrumentID uuid.UUID `gorm:"type:uuid;not null;index" json:"instrument_id"`

    // Holding information
    Quantity decimal.Decimal `gorm:"type:numeric(24,8);not null" json:"quantity"`
    AverageCost decimal.Decimal `gorm:"type:numeric(24,8);not null" json:"average_cost"`

    // Valuation information
    CostValue decimal.Decimal `gorm:"type:numeric(24,8);not null" json:"cost_value"`
    CarryingValue decimal.Decimal `gorm:"type:numeric(24,8);not null" json:"carrying_value"`
    MarketValue decimal.Decimal `gorm:"type:numeric(24,8);not null" json:"market_value"`

    Currency string `gorm:"size:3;not null" json:"currency"`

    // Position dates
    AcquisitionDate *time.Time `gorm:"type:date" json:"acquisition_date"`
    MaturityDate *time.Time `gorm:"type:date" json:"maturity_date"`

    // Lifecycle
    Status string `gorm:"size:20;not null;default:'ACTIVE';index" json:"status"`

    // Audit timestamps
    CreatedAt time.Time `json:"created_at"`
    UpdatedAt time.Time `json:"updated_at"`
    DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

    // GORM relationships
    Portfolio Portfolio `gorm:"foreignKey:PortfolioID;references:ID" json:"portfolio,omitempty"`
    Instrument Instrument `gorm:"foreignKey:InstrumentID;references:ID" json:"instrument,omitempty"`
}

func (p *InvestmentPosition) BeforeCreate(tx *gorm.DB) error {
    if p.ID == uuid.Nil {
        p.ID = uuid.New()
    }
    return nil
}