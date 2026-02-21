package main

import (
	"log"

	"hospital-information-system/config"
	"hospital-information-system/models"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	config.ConnectDatabase()

	hospitals := []models.Hospital{
		{
			Name:        "Hospital A",
			APIEndpoint: "https://hospital-a.api.co.th",
		},
		{
			Name:        "Hospital B",
			APIEndpoint: "https://hospital-b.api.co.th",
		},
	}

	for _, hospital := range hospitals {
		var existing models.Hospital
		if err := config.DB.Where("name = ?", hospital.Name).First(&existing).Error; err != nil {
			config.DB.Create(&hospital)
			log.Printf("Created hospital: %s\n", hospital.Name)
		} else {
			log.Printf("Hospital already exists: %s\n", hospital.Name)
		}
	}

	log.Println("Seed completed!")
}
