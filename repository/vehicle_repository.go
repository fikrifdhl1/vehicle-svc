package repository

import (
	"context"

	"github.com/fikrifdhl1/vehicle-svc/domain"
)

type VehicleRepository interface {
	Create(ctx context.Context, vehicle *domain.MsVehicle) error
	GetById(ctx context.Context, id int64) (*domain.MsVehicle, error)
	Find(ctx context.Context, column string, value string, page int, size int) ([]*domain.MsVehicle, error)
	Update(Ctx context.Context, vehicle *domain.MsVehicle) error
	Delete(ctx context.Context, id int64) error
}

type VehicleTypeRepository interface {
	Create(ctx context.Context, vehicleType *domain.MsVehicleType) error
	GetById(ctx context.Context, id int64) (*domain.MsVehicleType, error)
	Find(ctx context.Context, column string, value string, page int, size int) ([]*domain.MsVehicleType, error)
}
