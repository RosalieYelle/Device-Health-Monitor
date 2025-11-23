// Structs
package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// the “ are like a translator for the api (json) or mongoDB (where it goes)
type Device struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name        string             `bson:"name" json:"name"`
	Status      string             `bson:"status" json:"status"`
	LastChecked time.Time          `bson:"last_checked" json:"lastChecked"`
	Errors      []string           `bson:"errors" json:"errors"`
}
