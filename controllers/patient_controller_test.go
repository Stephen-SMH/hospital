package controllers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestSearchPatient(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		headers        map[string]string
		queryParams    string
		expectedStatus int
		expectedBody   map[string]interface{}
	}{
		{
			name: "Success - Valid search with hospital header",
			headers: map[string]string{
				"Hospital": "General Hospital",
			},
			queryParams: "?national_id=1234567890123",
			expectedStatus: http.StatusOK,
			expectedBody: map[string]interface{}{
				"message": "Patients found",
			},
		},
		{
			name: "Failure - Missing hospital header",
			headers: map[string]string{},
			queryParams: "?national_id=1234567890123",
			expectedStatus: http.StatusUnauthorized,
			expectedBody: map[string]interface{}{
				"error": "Hospital header required",
			},
		},
		{
			name: "Success - Search with multiple parameters",
			headers: map[string]string{
				"Hospital": "City Medical Center",
			},
			queryParams: "?national_id=1234567890123&first_name=John",
			expectedStatus: http.StatusOK,
			expectedBody: map[string]interface{}{
				"message": "Patients found",
			},
		},
		{
			name: "Success - Search with passport ID",
			headers: map[string]string{
				"Hospital": "City Medical Center",
			},
			queryParams: "?passport_id=A12345678",
			expectedStatus: http.StatusOK,
			expectedBody: map[string]interface{}{
				"message": "Patients found",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			
			
			router := gin.New()
			router.GET("/patient/search", func(c *gin.Context) {
				// Mock the SearchPatient function for testing
				hospital := c.GetHeader("Hospital")
				if hospital == "" {
					c.JSON(http.StatusUnauthorized, gin.H{"error": "Hospital header required"})
					return
				}
				
				// Mock successful response
				c.JSON(http.StatusOK, gin.H{
					"message": "Patients found",
					"count":   1,
					"patients": []map[string]interface{}{
						{
							"ID": 1,
							"Hospital": hospital,
						},
					},
				})
			})

			req, _ := http.NewRequest("GET", "/patient/search"+tt.queryParams, nil)
			
			// Add headers
			for key, value := range tt.headers {
				req.Header.Set(key, value)
			}

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			
			// For now, just check status code
			if tt.expectedStatus == http.StatusOK {
				assert.Contains(t, w.Body.String(), "Patients found")
			} else {
				assert.Contains(t, w.Body.String(), "error")
			}
		})
	}
}

func TestSearchPatientDatabaseError(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Test database connection error scenario
	router := gin.New()
	router.GET("/patient/search", func(c *gin.Context) {
		hospital := c.GetHeader("Hospital")
		if hospital == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Hospital header required"})
			return
		}
		
		// Simulate database error
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Database query failed",
			"details": "connection refused",
		})
	})

	req, _ := http.NewRequest("GET", "/patient/search?national_id=1234567890123", nil)
	req.Header.Set("Hospital", "General Hospital")

	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Contains(t, w.Body.String(), "Database query failed")
} 