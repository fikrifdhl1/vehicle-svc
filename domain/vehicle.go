package domain

import "time"

type MsVehicle struct {
	Id            int64     `json:"id"`
	VehicleTypeId int64     `json:"vehicle_type_id"`
	LicenseNumber string    `json:"license_number"`
	Brand         string    `json:"brand"`
	VehicleName   string    `json:"vehicle_name"`
	CreatedBy     string    `json:"created_by"`
	UpdatedBy     string    `json:"updated_by"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
