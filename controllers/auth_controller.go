package controllers

import (
	"database/sql"
	"net/http"
	"hospital-middleware/models"
	"github.com/gin-gonic/gin"
)

func CreateStaff(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var staff models.Staff
		if err := c.ShouldBindJSON(&staff); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
			return
		}
		_, err := db.Exec("INSERT INTO staff (username, password, hospital) VALUES ($1, $2, $3)", staff.Username, staff.Password, staff.Hospital)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create staff"})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"message": "Staff created"})
	}
}

func LoginStaff(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var staff models.Staff
		if err := c.ShouldBindJSON(&staff); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
			return
		}
		var dbStaff models.Staff
		err := db.QueryRow("SELECT id, username, password, hospital FROM staff WHERE username=$1 AND password=$2 AND hospital=$3",
			staff.Username, staff.Password, staff.Hospital).Scan(&dbStaff.ID, &dbStaff.Username, &dbStaff.Password, &dbStaff.Hospital)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
			return
		}
		// Token should be JWT. Using fake token for now
		c.JSON(http.StatusOK, gin.H{"token": "Bearer faketoken", "hospital": dbStaff.Hospital})
	}
}