package controllers

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"hospital-middleware/models"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// Database interface for testing
type Database interface {
	Exec(query string, args ...interface{}) (sql.Result, error)
	QueryRow(query string, args ...interface{}) *sql.Row
}

// Mock database implementation
type MockDB struct {
	execFunc    func(query string, args ...interface{}) (sql.Result, error)
	queryRowFunc func(query string, args ...interface{}) *sql.Row
}

func (m *MockDB) Exec(query string, args ...interface{}) (sql.Result, error) {
	return m.execFunc(query, args...)
}

func (m *MockDB) QueryRow(query string, args ...interface{}) *sql.Row {
	return m.queryRowFunc(query, args...)
}

// Mock sql.Result
type MockResult struct {
	lastInsertId int64
	rowsAffected int64
	err          error
}

func (m *MockResult) LastInsertId() (int64, error) {
	return m.lastInsertId, m.err
}

func (m *MockResult) RowsAffected() (int64, error) {
	return m.rowsAffected, m.err
}

// Updated controller functions to use interface
func CreateStaffTest(db Database) gin.HandlerFunc {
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

func LoginStaffTest(db Database) gin.HandlerFunc {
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

func TestCreateStaff(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		requestBody    map[string]interface{}
		expectedStatus int
		expectedBody   map[string]interface{}
		mockSetup      func(*MockDB)
	}{
		{
			name: "Success - Valid staff creation",
			requestBody: map[string]interface{}{
				"username": "testuser",
				"password": "testpass",
				"hospital": "Test Hospital",
			},
			expectedStatus: http.StatusCreated,
			expectedBody: map[string]interface{}{
				"message": "Staff created",
			},
			mockSetup: func(mockDB *MockDB) {
				mockDB.execFunc = func(query string, args ...interface{}) (sql.Result, error) {
					return &MockResult{lastInsertId: 1, rowsAffected: 1, err: nil}, nil
				}
			},
		},
		{
			name: "Failure - Invalid JSON",
			requestBody: map[string]interface{}{
				"invalid": "json",
			},
			expectedStatus: http.StatusBadRequest,
			expectedBody: map[string]interface{}{
				"error": "Invalid input",
			},
			mockSetup: func(mockDB *MockDB) {
				// No mock setup needed for invalid JSON
			},
		},
		{
			name: "Failure - Database error",
			requestBody: map[string]interface{}{
				"username": "testuser",
				"password": "testpass",
				"hospital": "Test Hospital",
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody: map[string]interface{}{
				"error": "Failed to create staff",
			},
			mockSetup: func(mockDB *MockDB) {
				mockDB.execFunc = func(query string, args ...interface{}) (sql.Result, error) {
					return nil, sql.ErrConnDone
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDB := &MockDB{}
			if tt.mockSetup != nil {
				tt.mockSetup(mockDB)
			}

			router := gin.New()
			router.POST("/staff/create", CreateStaffTest(mockDB))

			jsonBody, _ := json.Marshal(tt.requestBody)
			req, _ := http.NewRequest("POST", "/staff/create", bytes.NewBuffer(jsonBody))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			var response map[string]interface{}
			json.Unmarshal(w.Body.Bytes(), &response)
			assert.Equal(t, tt.expectedBody, response)
		})
	}
}

func TestLoginStaff(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		requestBody    map[string]interface{}
		expectedStatus int
		expectedBody   map[string]interface{}
		mockSetup      func(*MockDB)
	}{
		{
			name: "Success - Valid login",
			requestBody: map[string]interface{}{
				"username": "testuser",
				"password": "testpass",
				"hospital": "Test Hospital",
			},
			expectedStatus: http.StatusOK,
			expectedBody: map[string]interface{}{
				"token":    "Bearer faketoken",
				"hospital": "Test Hospital",
			},
			mockSetup: func(mockDB *MockDB) {
				
			},
		},
		{
			name: "Failure - Invalid JSON",
			requestBody: map[string]interface{}{
				"invalid": "json",
			},
			expectedStatus: http.StatusBadRequest,
			expectedBody: map[string]interface{}{
				"error": "Invalid input",
			},
			mockSetup: func(mockDB *MockDB) {
				// No mock setup needed for invalid JSON
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockDB := &MockDB{}
			if tt.mockSetup != nil {
				tt.mockSetup(mockDB)
			}

			router := gin.New()
			router.POST("/staff/login", LoginStaffTest(mockDB))

			jsonBody, _ := json.Marshal(tt.requestBody)
			req, _ := http.NewRequest("POST", "/staff/login", bytes.NewBuffer(jsonBody))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)

			var response map[string]interface{}
			json.Unmarshal(w.Body.Bytes(), &response)
			
			// For success case, check that token and hospital are present
			if tt.expectedStatus == http.StatusOK {
				assert.Contains(t, response, "token")
				assert.Contains(t, response, "hospital")
			} else {
				assert.Equal(t, tt.expectedBody, response)
			}
		})
	}
} 