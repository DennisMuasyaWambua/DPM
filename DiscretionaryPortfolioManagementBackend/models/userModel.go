package models

import "gorm.io/gorm"

type User struct {
	ID       int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	Name     string `gorm:"size:255; not null" json:"name"`
	Email    string `gorm:"size:255;unique; not null" json:"email"`
	Password string `gorm:"size:255; not null" json:"password"`
	Token   string `gorm:"size:255; not null" json:"token"`
	gorm.Model
}										