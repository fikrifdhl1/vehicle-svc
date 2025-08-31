package domain

import "time"

type MsVehicleType struct {
	Id          int64     `json:"id"`
	VehicleType string    `json:"vehicle_type"`
	CreatedAt   time.Time `json:"created_at"`
}
