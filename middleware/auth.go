package middleware

import (
	"net/http"
	"strings"

	"hospital-information-system/config"
	"hospital-information-system/models"
	"hospital-information-system/utils"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization format"})
			c.Abort()
			return
		}

		claims, err := utils.ValidateToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		// Validate staff still exists in database
		var staff models.Staff
		if err := config.DB.First(&staff, claims.StaffID).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Staff no longer exists"})
			c.Abort()
			return
		}

		// Validate hospital still exists
		var hospital models.Hospital
		if err := config.DB.First(&hospital, claims.HospitalID).Error; err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Hospital no longer exists"})
			c.Abort()
			return
		}

		c.Set("staff_id", claims.StaffID)
		c.Set("hospital_id", claims.HospitalID)
		c.Set("username", claims.Username)
		c.Next()
	}
}