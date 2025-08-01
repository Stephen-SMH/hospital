package controllers

import (
	"database/sql"
	"hospital-middleware/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

func SearchPatient(db *sql.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get hospital from header (in real app, this would come from JWT token)
		hospital := c.GetHeader("Hospital")
		if hospital == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Hospital header required"})
			return
		}

		// Get all optional search parameters
		nationalID := c.Query("national_id")
		passportID := c.Query("passport_id")
		firstName := c.Query("first_name")
		middleName := c.Query("middle_name")
		lastName := c.Query("last_name")
		dateOfBirth := c.Query("date_of_birth")
		phoneNumber := c.Query("phone_number")
		email := c.Query("email")

		// Build the base query with hospital restriction
		query := "SELECT id, first_name_th, middle_name_th, last_name_th, first_name_en, middle_name_en, last_name_en, date_of_birth, patient_hn, national_id, passport_id, phone_number, email, gender, hospital, created_at FROM patient WHERE hospital = $1"
		params := []interface{}{hospital}
		paramCount := 1

		// Add search conditions for each parameter
		if nationalID != "" {
			paramCount++
			query += " AND national_id = $" + string(rune('0'+paramCount))
			params = append(params, nationalID)
		}

		if passportID != "" {
			paramCount++
			query += " AND passport_id = $" + string(rune('0'+paramCount))
			params = append(params, passportID)
		}

		if firstName != "" {
			paramCount++
			query += " AND (first_name_th ILIKE '%' || $" + string(rune('0'+paramCount)) + " || '%' OR first_name_en ILIKE '%' || $" + string(rune('0'+paramCount)) + " || '%')"
			params = append(params, firstName)
		}

		if middleName != "" {
			paramCount++
			query += " AND (middle_name_th ILIKE '%' || $" + string(rune('0'+paramCount)) + " || '%' OR middle_name_en ILIKE '%' || $" + string(rune('0'+paramCount)) + " || '%')"
			params = append(params, middleName)
		}

		if lastName != "" {
			paramCount++
			query += " AND (last_name_th ILIKE '%' || $" + string(rune('0'+paramCount)) + " || '%' OR last_name_en ILIKE '%' || $" + string(rune('0'+paramCount)) + " || '%')"
			params = append(params, lastName)
		}

		if dateOfBirth != "" {
			paramCount++
			query += " AND date_of_birth = $" + string(rune('0'+paramCount))
			params = append(params, dateOfBirth)
		}

		if phoneNumber != "" {
			paramCount++
			query += " AND phone_number = $" + string(rune('0'+paramCount))
			params = append(params, phoneNumber)
		}

		if email != "" {
			paramCount++
			query += " AND email = $" + string(rune('0'+paramCount))
			params = append(params, email)
		}

		// Execute the query
		rows, err := db.Query(query, params...)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Database query failed", "details": err.Error()})
			return
		}
		defer rows.Close()

		// Scan results
		var patients []models.Patient
		for rows.Next() {
			var p models.Patient
			var createdAt interface{} // Ignore created_at column
			err := rows.Scan(
				&p.ID, &p.FirstNameTH, &p.MiddleNameTH, &p.LastNameTH,
				&p.FirstNameEN, &p.MiddleNameEN, &p.LastNameEN,
				&p.DateOfBirth, &p.PatientHN, &p.NationalID, &p.PassportID,
				&p.PhoneNumber, &p.Email, &p.Gender, &p.Hospital, &createdAt,
			)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to scan patient data", "details": err.Error()})
				return
			}
			patients = append(patients, p)
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Patients found",
			"count":   len(patients),
			"patients": patients,
		})
	}
}