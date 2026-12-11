package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)


type Mandate struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ClientID    uuid.UUID `gorm:"type:uuid;not null;index" json:"client_id"`
	MandateCode string    `gorm:"size:50;not null;uniqueIndex" json:"mandate_code"`
	Name        string    `gorm:"size:150;not null" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	BaseCurrency string   `gorm:"size:3;not null;default:'KES'" json:"base_currency"`
	StartDate   time.Time `gorm:"type:date;not null" json:"start_date"`
	EndDate     *time.Time `gorm:"type:date" json:"end_date"`
	Status      string    `gorm:"size:20;not null;default:'PENDING';index" json:"status"`

	Client     Client      `gorm:"foreignKey:ClientID;references:ClientID" json:"client,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}