package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ClientType string

type Status string

const (
	Individual ClientType = "Individual"
	Corporate  ClientType = "Corporate"
)

const (
	Pending  Status = "Pending"
	Active   Status = "Active"
	Inactive Status = "Suspended"
	Closed   Status = "Closed"
)

type Client struct {
	ClientID           uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"client_id"`
	Name               string     `gorm:"size:255; not null" json:"name"`
	Email              string     `gorm:"size:255;unique; not null" json:"email"`
	Phone              string     `gorm:"size:20; not null" json:"phone"`
	Address            string     `gorm:"size:255; not null" json:"address"`
	ClientType         ClientType `gorm:"type:varchar(20);check:client_type IN ('Individual','Corporate');not null" json:"client_type"`
	TradingName        string     `gorm:"size:255; " json:"trading_name"`
	RegistrationNumber string     `gorm:"size:100; " json:"registration_number"`
	TaxPin             string     `gorm:"size:100; not null " json:"tax_pin"`
	Country            string     `gorm:"size:100; not null " json:"country"`
	Status             Status     `gorm:"type:varchar(20);default:Pending;check:status IN('Pending','Active','Suspended','Closed');not null" json:"status"`
	Mandates  []Mandate  `gorm:"foreignKey:ClientID" json:"mandates,omitempty"`
	Portfolios []Portfolio `gorm:"foreignKey:ClientID" json:"portfolios,omitempty"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

type ClientContact struct {
	ID uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name string `gorm:"type:varchar(30);not null" json:"name"`
	Position string `gorm:"type:varchar(30);" json:"position"`
	Email string `gorm:"type:varchar(255); unique; not null" json:"email"`
	Phone string `gorm:"type:varchar(20)" json:"phone"`
	IsPrimary bool `gorm:"type:boolean;default:true" json:"is_primary_contact"`

}