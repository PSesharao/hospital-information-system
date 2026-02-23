package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"hospital-information-system/config"
	"hospital-information-system/handlers"
	"hospital-information-system/middleware"
	"hospital-information-system/models"
	"hospital-information-system/utils"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB() {
	db, _ := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	db.AutoMigrate(&models.Hospital{}, &models.Staff{}, &models.Patient{})
	config.DB = db
}

func setupRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	
	router.POST("/staff/create", handlers.CreateStaff)
	router.POST("/staff/login", handlers.LoginStaff)
	router.GET("/hospital-:hospital/patient/search/:id", handlers.GetHospitalAPatient)
	
	patientRoutes := router.Group("/patient")
	patientRoutes.Use(middleware.AuthMiddleware())
	{
		patientRoutes.GET("/search", handlers.SearchPatients)
	}
	
	return router
}

func TestMain(m *testing.M) {
	os.Setenv("JWT_SECRET", "test-secret")
	setupTestDB()
	code := m.Run()
	os.Exit(code)
}

func TestCreateStaff(t *testing.T) {
	setupTestDB()
	router := setupRouter()
	
	// Create hospital first
	hospital := models.Hospital{Name: "Test Hospital"}
	config.DB.Create(&hospital)
	
	tests := []struct {
		name           string
		payload        map[string]interface{}
		expectedStatus int
	}{
		{
			name: "Valid staff creation",
			payload: map[string]interface{}{
				"username": "testuser",
				"password": "password123",
				"hospital": "Test Hospital",
			},
			expectedStatus: 201,
		},
		{
			name: "Missing username",
			payload: map[string]interface{}{
				"password": "password123",
				"hospital": "Test Hospital",
			},
			expectedStatus: 400,
		},
		{
			name: "Missing password",
			payload: map[string]interface{}{
				"username": "testuser2",
				"hospital": "Test Hospital",
			},
			expectedStatus: 400,
		},
		{
			name: "Missing hospital",
			payload: map[string]interface{}{
				"username": "testuser3",
				"password": "password123",
			},
			expectedStatus: 400,
		},
		{
			name: "Short password",
			payload: map[string]interface{}{
				"username": "testuser4",
				"password": "123",
				"hospital": "Test Hospital",
			},
			expectedStatus: 400,
		},
		{
			name: "Hospital not found",
			payload: map[string]interface{}{
				"username": "testuser5",
				"password": "password123",
				"hospital": "Nonexistent Hospital",
			},
			expectedStatus: 404,
		},
		{
			name: "Duplicate username",
			payload: map[string]interface{}{
				"username": "testuser",
				"password": "password123",
				"hospital": "Test Hospital",
			},
			expectedStatus: 409,
		},
		{
			name: "Empty JSON",
			payload: map[string]interface{}{},
			expectedStatus: 400,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jsonPayload, _ := json.Marshal(tt.payload)
			req, _ := http.NewRequest("POST", "/staff/create", bytes.NewBuffer(jsonPayload))
			req.Header.Set("Content-Type", "application/json")
			
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			
			assert.Equal(t, tt.expectedStatus, w.Code)
			
			if tt.expectedStatus == 201 {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				staff := response["staff"].(map[string]interface{})
				assert.Contains(t, staff, "hospital_name")
				assert.Equal(t, "Test Hospital", staff["hospital_name"])
			}
		})
	}
}

func TestLoginStaff(t *testing.T) {
	setupTestDB()
	router := setupRouter()
	
	// Create hospital and staff
	hospital := models.Hospital{Name: "Login Hospital"}
	config.DB.Create(&hospital)
	
	createReq := map[string]interface{}{
		"username": "loginuser",
		"password": "password123",
		"hospital": "Login Hospital",
	}
	jsonPayload, _ := json.Marshal(createReq)
	req, _ := http.NewRequest("POST", "/staff/create", bytes.NewBuffer(jsonPayload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	
	tests := []struct {
		name           string
		payload        map[string]interface{}
		expectedStatus int
	}{
		{
			name: "Valid login",
			payload: map[string]interface{}{
				"username": "loginuser",
				"password": "password123",
				"hospital": "Login Hospital",
			},
			expectedStatus: 200,
		},
		{
			name: "Wrong password",
			payload: map[string]interface{}{
				"username": "loginuser",
				"password": "wrongpassword",
				"hospital": "Login Hospital",
			},
			expectedStatus: 401,
		},
		{
			name: "Wrong hospital",
			payload: map[string]interface{}{
				"username": "loginuser",
				"password": "password123",
				"hospital": "Wrong Hospital",
			},
			expectedStatus: 401,
		},
		{
			name: "Nonexistent user",
			payload: map[string]interface{}{
				"username": "nonexistent",
				"password": "password123",
				"hospital": "Login Hospital",
			},
			expectedStatus: 401,
		},
		{
			name: "Missing username",
			payload: map[string]interface{}{
				"password": "password123",
				"hospital": "Login Hospital",
			},
			expectedStatus: 400,
		},
		{
			name: "Missing password",
			payload: map[string]interface{}{
				"username": "loginuser",
				"hospital": "Login Hospital",
			},
			expectedStatus: 400,
		},
		{
			name: "Empty JSON",
			payload: map[string]interface{}{},
			expectedStatus: 400,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jsonPayload, _ := json.Marshal(tt.payload)
			req, _ := http.NewRequest("POST", "/staff/login", bytes.NewBuffer(jsonPayload))
			req.Header.Set("Content-Type", "application/json")
			
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			
			assert.Equal(t, tt.expectedStatus, w.Code)
			
			if tt.expectedStatus == 200 {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				assert.Contains(t, response, "token")
				staff := response["staff"].(map[string]interface{})
				assert.Contains(t, staff, "hospital_name")
				assert.Equal(t, "Login Hospital", staff["hospital_name"])
			}
		})
	}
}

func TestSearchPatients(t *testing.T) {
	setupTestDB()
	router := setupRouter()
	
	// Setup test data
	hospital1 := models.Hospital{Name: "Hospital 1"}
	hospital2 := models.Hospital{Name: "Hospital 2"}
	config.DB.Create(&hospital1)
	config.DB.Create(&hospital2)
	
	// Create staff for hospital 1
	staff := models.Staff{
		Username:     "searchuser",
		PasswordHash: "hashedpassword",
		HospitalID:   hospital1.ID,
	}
	config.DB.Create(&staff)
	
	// Create patients
	dob := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	nationalID := "1234567890123"
	passportID := "P123456789"
	firstName := "John"
	lastName := "Doe"
	email := "john@example.com"
	phone := "0812345678"
	gender := "M"
	
	patient1 := models.Patient{
		HospitalID:   hospital1.ID,
		PatientHN:    "HN001",
		NationalID:   &nationalID,
		PassportID:   &passportID,
		FirstNameEN:  &firstName,
		LastNameEN:   &lastName,
		DateOfBirth:  &dob,
		Email:        &email,
		PhoneNumber:  &phone,
		Gender:       &gender,
	}
	patient2 := models.Patient{
		HospitalID:  hospital2.ID,
		PatientHN:   "HN002",
		NationalID:  &nationalID,
		FirstNameEN: &firstName,
		LastNameEN:  &lastName,
	}
	config.DB.Create(&patient1)
	config.DB.Create(&patient2)
	
	// Generate token
	token, _ := utils.GenerateToken(staff.ID, staff.HospitalID, staff.Username)
	
	tests := []struct {
		name           string
		query          string
		token          string
		expectedStatus int
		expectedCount  int
	}{
		{
			name:           "Search with valid token",
			query:          "",
			token:          token,
			expectedStatus: 200,
			expectedCount:  1,
		},
		{
			name:           "Search by national ID",
			query:          "?national_id=1234567890123",
			token:          token,
			expectedStatus: 200,
			expectedCount:  1,
		},
		{
			name:           "Search by passport ID",
			query:          "?passport_id=P123456789",
			token:          token,
			expectedStatus: 200,
			expectedCount:  1,
		},
		{
			name:           "Search by first name",
			query:          "?first_name=John",
			token:          token,
			expectedStatus: 200,
			expectedCount:  1,
		},
		{
			name:           "Search by last name",
			query:          "?last_name=Doe",
			token:          token,
			expectedStatus: 200,
			expectedCount:  1,
		},
		{
			name:           "Search by email",
			query:          "?email=john@example.com",
			token:          token,
			expectedStatus: 200,
			expectedCount:  1,
		},
		{
			name:           "Search by phone",
			query:          "?phone_number=0812345678",
			token:          token,
			expectedStatus: 200,
			expectedCount:  1,
		},
		{
			name:           "Search by date of birth",
			query:          "?date_of_birth=1990-01-01",
			token:          token,
			expectedStatus: 200,
			expectedCount:  1,
		},
		{
			name:           "Search with multiple filters",
			query:          "?first_name=John&last_name=Doe",
			token:          token,
			expectedStatus: 200,
			expectedCount:  1,
		},
		{
			name:           "Search with no results",
			query:          "?first_name=NonExistent",
			token:          token,
			expectedStatus: 200,
			expectedCount:  0,
		},
		{
			name:           "Search with no token",
			query:          "",
			token:          "",
			expectedStatus: 401,
		},
		{
			name:           "Search with invalid token",
			query:          "",
			token:          "invalid-token",
			expectedStatus: 401,
		},
		{
			name:           "Search with malformed token",
			query:          "",
			token:          "not-a-jwt-token",
			expectedStatus: 401,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", "/patient/search"+tt.query, nil)
			if tt.token != "" {
				req.Header.Set("Authorization", "Bearer "+tt.token)
			}
			
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			
			assert.Equal(t, tt.expectedStatus, w.Code)
			
			if tt.expectedStatus == 200 {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				if response["count"] != nil {
					count := int(response["count"].(float64))
					assert.Equal(t, tt.expectedCount, count)
				}
				// Check hospital information is included
				assert.Contains(t, response, "hospital")
				hospital := response["hospital"].(map[string]interface{})
				assert.Contains(t, hospital, "id")
				assert.Contains(t, hospital, "name")
			}
		})
	}
}

func TestHospitalAPI(t *testing.T) {
	setupTestDB()
	router := setupRouter()
	
	// Create hospitals and patients
	hospitalA := models.Hospital{Name: "Hospital A"}
	hospitalB := models.Hospital{Name: "Hospital B"}
	config.DB.Create(&hospitalA)
	config.DB.Create(&hospitalB)
	
	// Create patients
	nationalID := "1000000000001"
	passportID := "P100000001"
	firstName := "John"
	lastName := "Smith"
	
	patient1 := models.Patient{
		HospitalID:  hospitalA.ID,
		PatientHN:   "HN001",
		NationalID:  &nationalID,
		PassportID:  &passportID,
		FirstNameEN: &firstName,
		LastNameEN:  &lastName,
	}
	config.DB.Create(&patient1)
	
	tests := []struct {
		name           string
		url            string
		expectedStatus int
	}{
		{
			name:           "Valid hospital A with national ID",
			url:            "/hospital-a/patient/search/1000000000001",
			expectedStatus: 200,
		},
		{
			name:           "Valid hospital A with passport ID",
			url:            "/hospital-a/patient/search/P100000001",
			expectedStatus: 200,
		},
		{
			name:           "Hospital A with non-existent patient",
			url:            "/hospital-a/patient/search/9999999999999",
			expectedStatus: 404,
		},
		{
			name:           "Non-existent hospital",
			url:            "/hospital-z/patient/search/1000000000001",
			expectedStatus: 404,
		},
		{
			name:           "Hospital B with Hospital A patient",
			url:            "/hospital-b/patient/search/1000000000001",
			expectedStatus: 404,
		},
		{
			name:           "Empty patient ID",
			url:            "/hospital-a/patient/search/",
			expectedStatus: 404,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", tt.url, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			
			assert.Equal(t, tt.expectedStatus, w.Code)
			
			if tt.expectedStatus == 200 {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				assert.Contains(t, response, "first_name_en")
				assert.Contains(t, response, "national_id")
			}
		})
	}
}

func TestAuthenticationMiddleware(t *testing.T) {
	setupTestDB()
	router := setupRouter()
	
	// Create hospital and staff
	hospital := models.Hospital{Name: "Auth Hospital"}
	config.DB.Create(&hospital)
	
	staff := models.Staff{
		Username:     "authuser",
		PasswordHash: "hashedpassword",
		HospitalID:   hospital.ID,
	}
	config.DB.Create(&staff)
	
	// Generate valid token
	validToken, _ := utils.GenerateToken(staff.ID, staff.HospitalID, staff.Username)
	
	tests := []struct {
		name           string
		authHeader     string
		expectedStatus int
	}{
		{
			name:           "Valid Bearer token",
			authHeader:     "Bearer " + validToken,
			expectedStatus: 200,
		},
		{
			name:           "Missing Authorization header",
			authHeader:     "",
			expectedStatus: 401,
		},
		{
			name:           "Invalid token format",
			authHeader:     "InvalidFormat " + validToken,
			expectedStatus: 401,
		},
		{
			name:           "Missing Bearer prefix",
			authHeader:     validToken,
			expectedStatus: 401,
		},
		{
			name:           "Invalid token",
			authHeader:     "Bearer invalid-token",
			expectedStatus: 401,
		},
		{
			name:           "Expired token",
			authHeader:     "Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE2MDk0NTkyMDB9.invalid",
			expectedStatus: 401,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", "/patient/search", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}
			
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			
			assert.Equal(t, tt.expectedStatus, w.Code)
		})
	}
}

func TestPatientSearchFilters(t *testing.T) {
	setupTestDB()
	router := setupRouter()
	
	// Setup test data
	hospital := models.Hospital{Name: "Filter Hospital"}
	config.DB.Create(&hospital)
	
	staff := models.Staff{
		Username:     "filteruser",
		PasswordHash: "hashedpassword",
		HospitalID:   hospital.ID,
	}
	config.DB.Create(&staff)
	
	// Create multiple patients with different data
	dob1 := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	dob2 := time.Date(1985, 5, 15, 0, 0, 0, 0, time.UTC)
	
	nationalID1 := "1111111111111"
	nationalID2 := "2222222222222"
	passportID1 := "P111111111"
	firstName1 := "Alice"
	firstName2 := "Bob"
	lastName1 := "Johnson"
	lastName2 := "Smith"
	email1 := "alice@test.com"
	email2 := "bob@test.com"
	phone1 := "0811111111"
	phone2 := "0822222222"
	
	patients := []models.Patient{
		{
			HospitalID:  hospital.ID,
			PatientHN:   "HN001",
			NationalID:  &nationalID1,
			PassportID:  &passportID1,
			FirstNameEN: &firstName1,
			LastNameEN:  &lastName1,
			DateOfBirth: &dob1,
			Email:       &email1,
			PhoneNumber: &phone1,
		},
		{
			HospitalID:  hospital.ID,
			PatientHN:   "HN002",
			NationalID:  &nationalID2,
			FirstNameEN: &firstName2,
			LastNameEN:  &lastName2,
			DateOfBirth: &dob2,
			Email:       &email2,
			PhoneNumber: &phone2,
		},
	}
	
	for _, patient := range patients {
		config.DB.Create(&patient)
	}
	
	token, _ := utils.GenerateToken(staff.ID, staff.HospitalID, staff.Username)
	
	tests := []struct {
		name           string
		query          string
		expectedCount  int
	}{
		{
			name:          "Search by national ID",
			query:         "?national_id=1111111111111",
			expectedCount: 1,
		},
		{
			name:          "Search by passport ID",
			query:         "?passport_id=P111111111",
			expectedCount: 1,
		},
		{
			name:          "Search by first name",
			query:         "?first_name=Alice",
			expectedCount: 1,
		},
		{
			name:          "Search by last name",
			query:         "?last_name=Smith",
			expectedCount: 1,
		},
		{
			name:          "Search by email",
			query:         "?email=alice@test.com",
			expectedCount: 1,
		},
		{
			name:          "Search by phone",
			query:         "?phone_number=0811111111",
			expectedCount: 1,
		},
		{
			name:          "Search by date of birth",
			query:         "?date_of_birth=1990-01-01",
			expectedCount: 1,
		},
		{
			name:          "Search with partial email",
			query:         "?email=alice",
			expectedCount: 1,
		},
		{
			name:          "Search with partial first name",
			query:         "?first_name=Ali",
			expectedCount: 1,
		},
		{
			name:          "Search with no results",
			query:         "?first_name=NonExistent",
			expectedCount: 0,
		},
		{
			name:          "Search all patients",
			query:         "",
			expectedCount: 2,
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", "/patient/search"+tt.query, nil)
			req.Header.Set("Authorization", "Bearer "+token)
			
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			
			assert.Equal(t, 200, w.Code)
			
			var response map[string]interface{}
			json.Unmarshal(w.Body.Bytes(), &response)
			count := int(response["count"].(float64))
			assert.Equal(t, tt.expectedCount, count)
			
			// Verify hospital information is included
			assert.Contains(t, response, "hospital")
			hospital := response["hospital"].(map[string]interface{})
			assert.Equal(t, "Filter Hospital", hospital["name"])
		})
	}
}