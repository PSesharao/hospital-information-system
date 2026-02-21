package models

import (
	"time"

	"gorm.io/gorm"
)

type Patient struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	HospitalID   uint           `gorm:"not null;index:idx_hospital_patient" json:"hospital_id"`
	PatientHN    string         `gorm:"not null" json:"patient_hn"`
	NationalID   *string        `gorm:"index:idx_hospital_national,priority:2;index:idx_national" json:"national_id"`
	PassportID   *string        `gorm:"index:idx_hospital_passport,priority:2;index:idx_passport" json:"passport_id"`
	FirstNameTH  *string        `json:"first_name_th"`
	MiddleNameTH *string        `json:"middle_name_th"`
	LastNameTH   *string        `json:"last_name_th"`
	FirstNameEN  *string        `json:"first_name_en"`
	MiddleNameEN *string        `json:"middle_name_en"`
	LastNameEN   *string        `json:"last_name_en"`
	DateOfBirth  *time.Time     `json:"date_of_birth"`
	PhoneNumber  *string        `json:"phone_number"`
	Email        *string        `json:"email"`
	Gender       *string        `gorm:"type:varchar(1);check:gender IN ('M', 'F')" json:"gender"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`

	// Relationships
	Hospital Hospital `gorm:"foreignKey:HospitalID;constraint:OnDelete:CASCADE" json:"hospital"`
}

// Add composite indexes for optimized queries
func (Patient) TableName() string {
	return "patients"
}
