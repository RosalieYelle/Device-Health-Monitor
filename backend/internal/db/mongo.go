// MongoDB connection
package db

import (
	//library for cancellation, timeouts and request-scoped values
	"context"
	//library for logging
	"log"
	//Time utilities (durations, timestamps)
	"time"
	//MongoDB go diver + options configure clients
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Package global vars uses pointers (*)
// Capitalized = public and lowercase private
var (
	Client           *mongo.Client
	DeviceCollection *mongo.Collection
	UserCollection   *mongo.Collection
)

// Connect initializes the MongoDB client and collections
func Connect(uri string, dbName string) {

	//creates a context with a 10s timeout.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	//schedule cancel after funct returns so cleaned up resources
	defer cancel()

	//connext to mongoDB with the context and options
	//options.Client().ApplyURI(uri): set the connection string, err if something goes wrong
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}

	// Ping to verify connection is still alive
	if err := client.Ping(ctx, nil); err != nil {
		log.Fatalf("MongoDB ping failed: %v", err)
	}

	log.Println("Connected to MongoDB")

	// Assign globals
	//store the connected client in the global Client to make it accessible to everyone
	Client = client
	//Gets handle to the "devices collection in the given datababe (doesnt hit the server yet prepares the handle)"
	DeviceCollection = client.Database(dbName).Collection("devices")
	//same as above but for users
	UserCollection = client.Database(dbName).Collection("users")
	MetricsCollection = client.Database(dbName).Collection("metrics")
}

func Disconnect() {
	if Client != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = Client.Disconnect(ctx)
	}
}
