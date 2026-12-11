package models

import (
	"time"

	"DiscretionaryPortfolioManagementBackend/helpers"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ChartOfAccount struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`

	// Account identification
	AccountCode string `gorm:"size:30;not null;uniqueIndex" json:"account_code"`
	AccountName string `gorm:"size:150;not null" json:"account_name"`
	Description string `gorm:"type:text" json:"description"`

	// Account classification
	AccountType helpers.AccountType        `gorm:"size:20;not null;index" json:"account_type"`
	Level       helpers.AccountLevel       `gorm:"size:20;not null;index" json:"level"`
	Statement   helpers.FinancialStatement `gorm:"size:5;not null" json:"statement"`

	// Hierarchical structure
	ParentAccountID *uuid.UUID       `gorm:"type:uuid;index" json:"parent_account_id"`
	ParentAccount   *ChartOfAccount  `gorm:"foreignKey:ParentAccountID;references:ID" json:"parent_account,omitempty"`
	ChildAccounts   []ChartOfAccount `gorm:"foreignKey:ParentAccountID;references:ID" json:"child_accounts,omitempty"`

	// Account behaviour
	IsHeaderAccount  bool `gorm:"not null;default:false" json:"is_header_account"`
	IsPostingAllowed bool `gorm:"not null;default:true" json:"is_posting_allowed"`
	IsActive         bool `gorm:"not null;default:true;index" json:"is_active"`

	// Normal balance: Dr or Cr
	NormalBalance helpers.NormalBalance `gorm:"size:10;not null" json:"normal_balance"`

	// Optional currency restriction
	Currency string `gorm:"size:3" json:"currency"`

	// Reference to the corresponding line in the legacy Rayaan workbook, for migration/reconciliation
	WorkbookLine string `gorm:"size:150" json:"workbook_line"`

	JournalLines []JournalLine `gorm:"foreignKey:AccountID" json:"journal_lines,omitempty"`

	// Audit fields
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}
