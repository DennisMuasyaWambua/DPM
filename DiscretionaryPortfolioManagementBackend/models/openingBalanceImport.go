package models

import (
	"time"

	"github.com/google/uuid"
)

// OpeningBalanceImport records a single upload of historical fixed deposit
// placements (opening balances) for a portfolio, for audit/traceability.
type OpeningBalanceImport struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	PortfolioID uuid.UUID `gorm:"type:uuid;not null;index" json:"portfolio_id"`

	FileName     string `gorm:"size:255" json:"file_name"`
	RowCount     int    `gorm:"not null;default:0" json:"row_count"`
	SuccessCount int    `gorm:"not null;default:0" json:"success_count"`
	FailureCount int    `gorm:"not null;default:0" json:"failure_count"`
	Errors       string `gorm:"type:text" json:"errors"`

	Portfolio     Portfolio      `gorm:"foreignKey:PortfolioID;references:ID" json:"portfolio,omitempty"`
	FixedDeposits []FixedDeposit `gorm:"foreignKey:OpeningBalanceImportID" json:"fixed_deposits,omitempty"`

	CreatedAt time.Time `json:"created_at"`
}
