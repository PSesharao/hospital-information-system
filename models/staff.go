package models

import (
	"time"

	"gorm.io/gorm"
)

type Staff struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Username     string         `gorm:"unique;not null" json:"username"`
	PasswordHash string         `gorm:"not null" json:"-"`
	HospitalID   uint           `gorm:"not null;index" json:"hospital_id"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	Hospital Hospital `gorm:"foreignKey:HospitalID;constraint:OnDelete:CASCADE" json:"hospital"`
}
