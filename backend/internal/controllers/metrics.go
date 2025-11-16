package controllers

import (
	"math/rand"
	"net/http"
	"time"

	"backend/internal/db"
	"backend/internal/models"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// POST /devices/:id/metrics
func CreateMetrics(c *gin.Context) {
	// Get device ID from URL
	deviceIDHex := c.Param("id")
	deviceID, err := primitive.ObjectIDFromHex(deviceIDHex)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid device ID"})
		return
	}

	// Generate random metrics
	metrics := models.Metrics{
		ID:        primitive.NewObjectID(),
		DeviceID:  deviceID,
		CPUUsage:  rand.Intn(100),   // 0–99 %
		Memory:    rand.Intn(16000), // MB
		Network:   rand.Intn(1000),  // Mbps
		Timestamp: time.Now(),
	}

	// Insert into MongoDB
	_, err = db.MetricsCollection.InsertOne(c.Request.Context(), metrics)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Respond with JSON
	c.JSON(http.StatusOK, metrics)
}
