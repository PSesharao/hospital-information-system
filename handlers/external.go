package handlers

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"hospital-information-system/config"
	"hospital-information-system/models"

	"github.com/gin-gonic/gin"
)

type HospitalAPatient struct {
	FirstNameTH  *string    `json:"first_name_th" example:"จอห์น"`
	MiddleNameTH *string    `json:"middle_name_th" example:"ไมเคิล"`
	LastNameTH   *string    `json:"last_name_th" example:"โด"`
	FirstNameEN  *string    `json:"first_name_en" example:"John"`
	MiddleNameEN *string    `json:"middle_name_en" example:"Michael"`
	LastNameEN   *string    `json:"last_name_en" example:"Doe"`
	DateOfBirth  *time.Time `json:"date_of_birth" example:"1990-01-01T00:00:00Z"`
	PatientHN    string     `json:"patient_hn" example:"HN001"`
	NationalID   *string    `json:"national_id" example:"1234567890123"`
	PassportID   *string    `json:"passport_id" example:"P123456789"`
	PhoneNumber  *string    `json:"phone_number" example:"0812345678"`
	Email        *string    `json:"email" example:"john.doe@hospitala.com"`
	Gender       *string    `json:"gender" example:"M"`
}

// GetHospitalAPatient godoc
// @Summary Get patient from external hospital API
// @Description Retrieve patient information from external hospital system by national ID or passport ID
// @Tags External Hospital API
// @Accept json
// @Produce json
// @Param hospital path string true "Hospital identifier (a, b, c, etc.)" example("a")
// @Param id path string true "Patient National ID or Passport ID" example("1234567890123")
// @Success 200 {object} HospitalAPatient "Patient found"
// @Failure 404 {object} ErrorResponse "Hospital or patient not found"
// @Router /hospital-{hospital}/patient/search/{id} [get]
func GetHospitalAPatient(c *gin.Context) {
	id := c.Param("id")
	hospitalParam := c.Param("hospital") // Gets "a", "b", "c", "k", etc.
	
	// Convert hospital parameter to hospital name
	hospitalName := fmt.Sprintf("Hospital %s", strings.ToUpper(hospitalParam))
	
	// Find hospital by name
	var hospital models.Hospital
	if err := config.DB.Where("name = ?", hospitalName).First(&hospital).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf("%s does not exist in our system", hospitalName)})
		return
	}
	
	// Search patient by national_id or passport_id in the hospital
	var patient models.Patient
	query := config.DB.Where("hospital_id = ?", hospital.ID)
	query = query.Where("national_id = ? OR passport_id = ?", id, id)
	
	if err := query.First(&patient).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": fmt.Sprintf("Patient %s is not found in %s", id, hospitalName)})
		return
	}
	
	// Convert to Hospital API format
	response := HospitalAPatient{
		FirstNameTH:  patient.FirstNameTH,
		MiddleNameTH: patient.MiddleNameTH,
		LastNameTH:   patient.LastNameTH,
		FirstNameEN:  patient.FirstNameEN,
		MiddleNameEN: patient.MiddleNameEN,
		LastNameEN:   patient.LastNameEN,
		DateOfBirth:  patient.DateOfBirth,
		PatientHN:    patient.PatientHN,
		NationalID:   patient.NationalID,
		PassportID:   patient.PassportID,
		PhoneNumber:  patient.PhoneNumber,
		Email:        patient.Email,
		Gender:       patient.Gender,
	}
	
	c.JSON(http.StatusOK, response)
}