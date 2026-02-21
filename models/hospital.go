package models

import (
	"time"

	"gorm.io/gorm"
)

type Hospital struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Name        string         `gorm:"unique;not null" json:"name"`
	APIEndpoint string         `gorm:"not null" json:"api_endpoint"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	Staff    []Staff   `gorm:"foreignKey:HospitalID;constraint:OnDelete:CASCADE" json:"-"`
	Patients []Patient `gorm:"foreignKey:HospitalID;constraint:OnDelete:CASCADE" json:"-"`
}
