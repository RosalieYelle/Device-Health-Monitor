package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Metrics struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	DeviceID  primitive.ObjectID `bson:"device_id" json:"deviceId"`
	CPUUsage  int                `bson:"cpu_usage" json:"cpuUsage"`
	Memory    int                `bson:"memory" json:"memory"`
	Network   int                `bson:"network" json:"network"`
	Timestamp time.Time          `bson:"timestamp" json:"timestamp"`
}
