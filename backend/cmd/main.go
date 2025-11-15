package main

import (
	"backend/internal/db"
	"log"
	"os"
)

func main() {
	mongoURI := os.Getenv("MONGO_URI")
	dbName := os.Getenv("DB_NAME")

	if mongoURI == "" || dbName == "" {
		log.Fatal("Missing environment variables MONGO_URI")
	} else if dbName == "" {
		log.Fatal("Missing environment variables DB_NAME")
	}
	db.Connect(mongoURI, dbName)

	// Example usage
	log.Println("Device collection ready:", db.DeviceCollection.Name())
}
