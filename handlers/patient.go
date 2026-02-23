package handlers

import (
	"net/http"
	"time"

	"hospital-information-system/config"
	"hospital-information-system/models"

	"github.com/gin-gonic/gin"
)

type PatientSearchRequest struct {
	NationalID   *string `form:"national_id" example:"1234567890123"`
	PassportID   *string `form:"passport_id" example:"P123456789"`
	FirstName    *string `form:"first_name" example:"John"`
	MiddleName   *string `form:"middle_name" example:"Michael"`
	LastName     *string `form:"last_name" example:"Doe"`
	DateOfBirth  *string `form:"date_of_birth" example:"1990-01-01"`
	PhoneNumber  *string `form:"phone_number" example:"0812345678"`
	Email        *string `form:"email" example:"john.doe@example.com"`
}

type PatientSearchResponse struct {
	Patients []models.Patient `json:"patients"`
	Count    int              `json:"count" example:"5"`
	Hospital HospitalInfo     `json:"hospital"`
}

type HospitalInfo struct {
	ID   uint   `json:"id" example:"1"`
	Name string `json:"name" example:"General Hospital"`
}

// SearchPatients godoc
// @Summary Search patients
// @Description Search patients within the authenticated staff's hospital using various filters
// @Tags Patient
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param national_id query string false "National ID"
// @Param passport_id query string false "Passport ID"
// @Param first_name query string false "First name (Thai or English)"
// @Param middle_name query string false "Middle name (Thai or English)"
// @Param last_name query string false "Last name (Thai or English)"
// @Param date_of_birth query string false "Date of birth (YYYY-MM-DD)"
// @Param phone_number query string false "Phone number"
// @Param email query string false "Email address"
// @Success 200 {object} PatientSearchResponse "Patients found"
// @Failure 400 {object} ErrorResponse "Bad request"
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /patient/search [get]
func SearchPatients(c *gin.Context) {
	hospitalID, exists := c.Get("hospital_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Hospital ID not found"})
		return
	}

	var req PatientSearchRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	query := config.DB.Where("hospital_id = ?", hospitalID)

	if req.NationalID != nil && *req.NationalID != "" {
		query = query.Where("national_id = ?", *req.NationalID)
	}
	if req.PassportID != nil && *req.PassportID != "" {
		query = query.Where("passport_id = ?", *req.PassportID)
	}
	if req.FirstName != nil && *req.FirstName != "" {
		query = query.Where("first_name_th LIKE ? OR first_name_en LIKE ?", "%"+*req.FirstName+"%", "%"+*req.FirstName+"%")
	}
	if req.MiddleName != nil && *req.MiddleName != "" {
		query = query.Where("middle_name_th LIKE ? OR middle_name_en LIKE ?", "%"+*req.MiddleName+"%", "%"+*req.MiddleName+"%")
	}
	if req.LastName != nil && *req.LastName != "" {
		query = query.Where("last_name_th LIKE ? OR last_name_en LIKE ?", "%"+*req.LastName+"%", "%"+*req.LastName+"%")
	}
	if req.DateOfBirth != nil && *req.DateOfBirth != "" {
		if dob, err := time.Parse("2006-01-02", *req.DateOfBirth); err == nil {
			query = query.Where("date_of_birth = ?", dob)
		}
	}
	if req.PhoneNumber != nil && *req.PhoneNumber != "" {
		query = query.Where("phone_number = ?", *req.PhoneNumber)
	}
	if req.Email != nil && *req.Email != "" {
		query = query.Where("email LIKE ?", "%"+*req.Email+"%")
	}

	var patients []models.Patient
	if err := query.Select("id, hospital_id, patient_hn, national_id, passport_id, first_name_th, middle_name_th, last_name_th, first_name_en, middle_name_en, last_name_en, date_of_birth, phone_number, email, gender, created_at, updated_at").Find(&patients).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to search patients"})
		return
	}

	// Get hospital information
	var hospital models.Hospital
	config.DB.First(&hospital, hospitalID)

	c.JSON(http.StatusOK, gin.H{
		"patients": patients,
		"count":    len(patients),
		"hospital": gin.H{
			"id":   hospital.ID,
			"name": hospital.Name,
		},
	})
}