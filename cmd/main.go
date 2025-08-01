// cmd/main.go
package main

import (
	"hospital-middleware/config"
	"hospital-middleware/routes"
	"log"
)

func main() {
	// Initialize database connection
	db := config.InitDB()
	defer db.Close()

	// Setup router with database
	r := routes.SetupRouter(db)

	log.Println("Hospital Middleware is starting on :8080")
	r.Run(":8080") // Starts the server at localhost:8080
}
