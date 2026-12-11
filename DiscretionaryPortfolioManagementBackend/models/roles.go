package models

import "gorm.io/gorm"

type Role struct {
	ID   int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	Name string `gorm:"size:255;unique; not null" json:"role_name"`
	gorm.Model
}

type Permission struct{
	ID   int64  `gorm:"primaryKey;autoIncrement" json:"id"`
	Name string `gorm:"size:255;unique; not null" json:"permission_name"`
}