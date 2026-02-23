package handlers

import (
	"fmt"
	"net/http"

	"hospital-information-system/config"
	"hospital-information-system/models"
	"hospital-information-system/utils"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type CreateStaffRequest struct {
	Username string `json:"username" binding:"required" example:"doctor1"`
	Password string `json:"password" binding:"required,min=6" example:"password123"`
	Hospital string `json:"hospital" binding:"required" example:"General Hospital"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required" example:"doctor1"`
	Password string `json:"password" binding:"required" example:"password123"`
	Hospital string `json:"hospital" binding:"required" example:"General Hospital"`
}

type StaffResponse struct {
	ID           uint   `json:"id" example:"1"`
	Username     string `json:"username" example:"doctor1"`
	HospitalID   uint   `json:"hospital_id" example:"1"`
	HospitalName string `json:"hospital_name" example:"General Hospital"`
}

type LoginResponse struct {
	Message string        `json:"message" example:"Login successful"`
	Token   string        `json:"token" example:"eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."`
	Staff   StaffResponse `json:"staff"`
}

type ErrorResponse struct {
	Error string `json:"error" example:"Invalid request"`
}

// CreateStaff godoc
// @Summary Create a new staff member
// @Description Create a new staff member with username, password, and hospital
// @Tags Staff
// @Accept json
// @Produce json
// @Param request body CreateStaffRequest true "Staff creation request"
// @Success 201 {object} map[string]interface{} "Staff created successfully"
// @Failure 400 {object} ErrorResponse "Bad request"
// @Failure 404 {object} ErrorResponse "Hospital not found"
// @Failure 409 {object} ErrorResponse "Username already exists"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /staff/create [post]
func CreateStaff(c *gin.Context) {
	var req CreateStaffRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Find hospital
	var hospital models.Hospital
	if err := config.DB.Where("name = ?", req.Hospital).First(&hospital).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Hospital not found"})
		return
	}

	// Check if username already exists
	var existingStaff models.Staff
	if err := config.DB.Where("username = ?", req.Username).First(&existingStaff).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Username already exists"})
		return
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	// Create staff
	staff := models.Staff{
		Username:     req.Username,
		PasswordHash: string(hashedPassword),
		HospitalID:   hospital.ID,
	}

	if err := config.DB.Create(&staff).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create staff"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Staff created successfully",
		"staff": gin.H{
			"id":            staff.ID,
			"username":      staff.Username,
			"hospital_id":   staff.HospitalID,
			"hospital_name": hospital.Name,
		},
	})
}

// LoginStaff godoc
// @Summary Staff login
// @Description Authenticate staff member and return JWT token
// @Tags Staff
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Login request"
// @Success 200 {object} LoginResponse "Login successful"
// @Failure 400 {object} ErrorResponse "Bad request"
// @Failure 401 {object} ErrorResponse "Unauthorized"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /staff/login [post]
func LoginStaff(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Find hospital
	var hospital models.Hospital
	if err := config.DB.Where("name = ?", req.Hospital).First(&hospital).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": fmt.Sprintf("Hospital '%s' does not exist", req.Hospital)})
		return
	}

	// Find staff
	var staff models.Staff
	if err := config.DB.Where("username = ? AND hospital_id = ?", req.Username, hospital.ID).First(&staff).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": fmt.Sprintf("Staff '%s' does not exist in %s", req.Username, req.Hospital)})
		return
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(staff.PasswordHash), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid password"})
		return
	}

	// Generate JWT token
	token, err := utils.GenerateToken(staff.ID, staff.HospitalID, staff.Username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Login successful",
		"token":   token,
		"staff": gin.H{
			"id":            staff.ID,
			"username":      staff.Username,
			"hospital_id":   staff.HospitalID,
			"hospital_name": hospital.Name,
		},
	})
}
