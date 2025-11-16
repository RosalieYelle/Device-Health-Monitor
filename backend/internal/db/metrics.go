package db

import "go.mongodb.org/mongo-driver/mongo"

var MetricsCollection *mongo.Collection

func InitMetricsCollection(client *mongo.Client, dbName string) {
	MetricsCollection = client.Database(dbName).Collection("metrics")
}
