// Starts the server
package main

import (
	"backend/internal/controllers"
	"backend/internal/db"
	"log"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	mongoURI := os.Getenv("MONGO_URI")
	dbName := os.Getenv("DB_NAME")

	if mongoURI == "" {
		log.Fatal("Missing environment variables MONGO_URI")
	} else if dbName == "" {
		log.Fatal("Missing environment variables DB_NAME")
	}
	db.Connect(mongoURI, dbName)

	// Example usage
	log.Println("Device collection ready:", db.DeviceCollection.Name())

	// Initialize Gin router
	r := gin.Default()

	// Device CRUD
	r.POST("/devices/create", controllers.CreateDevice)
	r.GET("/devices", controllers.GetDevices)
	r.PUT("/devices/update", controllers.UpdateDevice)
	r.DELETE("/devices/delete", controllers.DeleteDevice)

	// Metrics endpoint
	r.POST("/devices/:id/metrics", controllers.CreateMetrics)

	log.Println("🚀 Server running on http://localhost:8080")
	r.Run(":8080")
}
