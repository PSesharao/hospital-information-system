package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"hospital-information-system/config"
	_ "hospital-information-system/docs"
	"hospital-information-system/handlers"
	"hospital-information-system/middleware"
	"hospital-information-system/models"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Hospital Information System API
// @version 1.0
// @description A middleware system for searching and displaying patient information from Hospital Information Systems (HIS).
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost
// @BasePath /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Connect to database
	config.ConnectDatabase()

	// Seed data
	seedData()

	router := gin.Default()

	// Swagger endpoint
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "healthy",
			"message": "Hospital Information System API is running",
		})
	})

	// Staff routes
	router.POST("/staff/create", handlers.CreateStaff)
	router.POST("/staff/login", handlers.LoginStaff)

	// Hospital APIs (dynamic - accepts any hospital)
	router.GET("/hospital-:hospital/patient/search/:id", handlers.GetHospitalAPatient)

	// Patient routes (protected)
	patientRoutes := router.Group("/patient")
	patientRoutes.Use(middleware.AuthMiddleware())
	{
		patientRoutes.GET("/search", handlers.SearchPatients)
	}

	router.Run(":8080")
}
func seedData() {
	// Create hospitals
	hospitalNames := []string{"Hospital A", "Hospital B", "Hospital C"}
	var hospitals []models.Hospital
	
	for _, name := range hospitalNames {
		hospital := models.Hospital{Name: name}
		config.DB.FirstOrCreate(&hospital, models.Hospital{Name: name})
		hospitals = append(hospitals, hospital)
	}

	// 30 unique patient names with Thai translations (10 per hospital)
	allPatientNames := []struct {
		FirstEN, LastEN, FirstTH, LastTH string
		Gender                           string
	}{
		// Hospital A patients (1-10)
		{"John", "Smith", "จอห์น", "สมิธ", "M"},
		{"Sarah", "Johnson", "ซาร่าห์", "จอห์นสัน", "F"},
		{"Michael", "Brown", "ไมเคิล", "บราวน์", "M"},
		{"Emily", "Davis", "เอมิลี่", "เดวิส", "F"},
		{"David", "Wilson", "เดวิด", "วิลสัน", "M"},
		{"Jessica", "Miller", "เจสสิก้า", "มิลเลอร์", "F"},
		{"Robert", "Moore", "โรเบิร์ต", "มัวร์", "M"},
		{"Ashley", "Taylor", "แอชลีย์", "เทย์เลอร์", "F"},
		{"James", "Anderson", "เจมส์", "แอนเดอร์สัน", "M"},
		{"Amanda", "Thomas", "อแมนด้า", "โทมัส", "F"},
		// Hospital B patients (11-20)
		{"Christopher", "Jackson", "คริสโตเฟอร์", "แจ็คสัน", "M"},
		{"Jennifer", "White", "เจนนิเฟอร์", "ไวท์", "F"},
		{"Matthew", "Harris", "แมทธิว", "แฮร์ริส", "M"},
		{"Lisa", "Martin", "ลิซ่า", "มาร์ติน", "F"},
		{"Daniel", "Thompson", "แดเนียล", "ทอมป์สัน", "M"},
		{"Michelle", "Garcia", "มิเชล", "การ์เซีย", "F"},
		{"Anthony", "Martinez", "แอนโทนี่", "มาร์ติเนซ", "M"},
		{"Kimberly", "Robinson", "คิมเบอร์ลี่", "โรบินสัน", "F"},
		{"Mark", "Clark", "มาร์ค", "คลาร์ก", "M"},
		{"Donna", "Rodriguez", "ดอนน่า", "โรดริเกซ", "F"},
		// Hospital C patients (21-30)
		{"Paul", "Lewis", "พอล", "ลูอิส", "M"},
		{"Nancy", "Lee", "แนนซี่", "ลี", "F"},
		{"Steven", "Walker", "สตีเวน", "วอล์กเกอร์", "M"},
		{"Karen", "Hall", "คาเรน", "ฮอลล์", "F"},
		{"Kenneth", "Allen", "เคนเนธ", "อัลเลน", "M"},
		{"Betty", "Young", "เบ็ตตี้", "ยัง", "F"},
		{"Edward", "Hernandez", "เอ็ดเวิร์ด", "เฮอร์นันเดซ", "M"},
		{"Helen", "King", "เฮเลน", "คิง", "F"},
		{"Jason", "Wright", "เจสัน", "ไรท์", "M"},
		{"Sandra", "Lopez", "แซนดร้า", "โลเปซ", "F"},
	}

	// Create 10 patients for each hospital with unique names
	patientCounter := 1
	for hospitalIndex, hospital := range hospitals {
		for j := 0; j < 10; j++ {
			nameIndex := hospitalIndex*10 + j // Unique index for each patient
			patientData := allPatientNames[nameIndex]
			
			nationalID := fmt.Sprintf("%013d", 1000000000000+int64(patientCounter))
			passportID := fmt.Sprintf("P%09d", 100000000+patientCounter)
			phone := fmt.Sprintf("08%08d", 10000000+patientCounter)
			email := fmt.Sprintf("%s.%s@%s.com", 
				strings.ToLower(patientData.FirstEN),
				strings.ToLower(patientData.LastEN),
				strings.ToLower(strings.ReplaceAll(hospital.Name, " ", "")))
			
			dob := time.Date(1980+(patientCounter%40), time.Month((patientCounter%12)+1), (patientCounter%28)+1, 0, 0, 0, 0, time.UTC)

			patient := models.Patient{
				HospitalID:  hospital.ID,
				PatientHN:   fmt.Sprintf("HN%03d", patientCounter),
				NationalID:  &nationalID,
				PassportID:  &passportID,
				FirstNameEN: &patientData.FirstEN,
				LastNameEN:  &patientData.LastEN,
				FirstNameTH: &patientData.FirstTH,
				LastNameTH:  &patientData.LastTH,
				DateOfBirth: &dob,
				PhoneNumber: &phone,
				Email:       &email,
				Gender:      &patientData.Gender,
			}

			config.DB.FirstOrCreate(&patient, models.Patient{PatientHN: patient.PatientHN, HospitalID: hospital.ID})
			patientCounter++
		}
	}

	log.Println("Seed data created successfully!")
}