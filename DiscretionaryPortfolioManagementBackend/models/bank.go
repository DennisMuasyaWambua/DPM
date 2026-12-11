package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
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

	FixedDeposits []FixedDeposit `gorm:"foreignKey:BankID" json:"fixed_deposits,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}