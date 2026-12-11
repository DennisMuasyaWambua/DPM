package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)
type Portfolio struct{
	ID uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ClientID  uuid.UUID `gorm:"type:uuid;not null;index" json:"client_id"`
	CustodianBankID uuid.UUID `gorm:"type:uuid;not null;index" json:"custodian_bank_id"`

	PortfolioCode string `gorm:"size:50;not null; uniqueIndex" json:"portfolio_code"`
	Name          string `gorm:"size:150;not null" json:"name"`
	
	// portfolio configuration 
	BaseCurrency      string `gorm:"size:3;not null;default:'USD'" json:"base_currency"`
	InceptionDate     time.Time `gorm:"type:date;not null" json:"inception_date"`
	ValuationFrequency string `gorm:"size:30;not null;default:'DAILY'" json:"valuation_frequency"`
	AccountingBasis    string `gorm:"size:30;not null;default:'IFRS'" json:"accounting_basis"`

	// portfolio assets
	// Positions   []InvestmentPosition `gorm:"foreignKey:PortfolioID;references:ID" json:"positions,omitempty"`
	
	// Lifecycle
	Status string `gorm:"size:20;not null;default:'PENDING';index" json:"status"`

	// Relationships
	Client Client `gorm:"foreignKey:ClientID;references:ClientID" json:"client,omitempty"`
	CustodianBank Bank `gorm:"foreignKey:CustodianBankID;references:ID" json:"custodian_bank,omitempty"`

	// timestamps
	CreatedAt time.Time
    UpdatedAt time.Time
    DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

}