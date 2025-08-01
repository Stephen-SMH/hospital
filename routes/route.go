package routes

import (
	"database/sql"
	"hospital-middleware/controllers"
	"github.com/gin-gonic/gin"
)

func SetupRouter(db *sql.DB) *gin.Engine {
	r := gin.Default()

	r.POST("/staff/create", controllers.CreateStaff(db))
	r.POST("/staff/login", controllers.LoginStaff(db))

	r.GET("/patient/search", controllers.SearchPatient(db))

	return r
}