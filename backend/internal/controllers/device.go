package controllers

import (
	"net/http"
	"time"

	"backend/internal/db"
	"backend/internal/models"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// CreateDevice - POST /devices
// both request and response
func CreateDevice(c *gin.Context) {
	var device models.Device
	// c.BindJSON(&device) automatically parse incoming JSON body into the device struct
	if err := c.BindJSON(&device); err != nil {
		// return 400 bad request
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	//Create the ids and time
	device.ID = primitive.NewObjectID()
	device.LastChecked = time.Now()

	//adds it to the db
	//c.request.context(): passes the request's context
	_, err := db.DeviceCollection.InsertOne(c.Request.Context(), device)
	if err != nil {
		//500 internal server error
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// if everything works respond with 200ok + newly created device JSON
	c.JSON(http.StatusOK, device)
}

// GetDevices - GET /devices
func GetDevices(c *gin.Context) {
	//mongoDB query with empty filter
	cursor, err := db.DeviceCollection.Find(c.Request.Context(), bson.M{})
	if err != nil {
		//Error message 500 internal server error
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	//on func return clear the cursor
	defer cursor.Close(c.Request.Context())

	//null device slice
	var devices []models.Device
	//read all docs from cursor and decodes them in the device slice
	if err := cursor.All(c.Request.Context(), &devices); err != nil {
		//500 internal erver error
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	//send ok + devices list
	c.JSON(http.StatusOK, devices)
}

// GetDevice - GET /devices/:id
func GetDevice(c *gin.Context) {
	//Extact the :id path from the url
	id := c.Param("id")
	//convert string to MongoDB object
	objID, err := primitive.ObjectIDFromHex(id)
	//if string isnt a valid ObjectID (wrong length & invalid characthers)
	if err != nil {
		//send 400 bad request
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	//Make filter for MongoDB
	filter := bson.M{"_id": objID}
	var device models.Device
	//queries mongoDB to find, and decodes the result into the device struct
	err = db.DeviceCollection.FindOne(c.Request.Context(), filter).Decode(&device)
	if err != nil {
		//404 Not Found
		c.JSON(http.StatusNotFound, gin.H{"error": "Device not found"})
		return
	}

	//send ok and the device
	c.JSON(http.StatusOK, device)
}

// UpdateDevice - PUT /devices/:id
func UpdateDevice(c *gin.Context) {
	//Extract the :id path from the url
	id := c.Param("id")
	//change into MongoDB
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		//400 Bad Request
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}

	var device models.Device
	//parse resquet to JSON
	if err := c.BindJSON(&device); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	//filter to get id object
	filter := bson.M{"_id": objID}
	// filter for updates (set to wtv was provided in request body)
	update := bson.M{"$set": bson.M{"status": device.Status, "last_checked": time.Now()}}

	// Return the updated document
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)
	var updatedDevice models.Device
	err = db.DeviceCollection.FindOneAndUpdate(c.Request.Context(), filter, update, opts).Decode(&updatedDevice)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	//200 OK + device
	c.JSON(http.StatusOK, device)
}

// DeleteDevice - DELETE /devices/:id
func DeleteDevice(c *gin.Context) {
	//Extract the :id path from the url
	id := c.Param("id")
	//change into MongoDB
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		//400 Bad Request
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID format"})
		return
	}
	//Delete in the MongoDB
	_, err = db.DeviceCollection.DeleteOne(c.Request.Context(), bson.M{"_id": objID})
	if err != nil {
		//400
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.Status(http.StatusNoContent)
}
