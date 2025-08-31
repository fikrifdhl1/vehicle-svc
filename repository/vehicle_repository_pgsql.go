package repository

import (
	"context"
	"strconv"

	"github.com/fikrifdhl1/vehicle-svc/domain"
	"github.com/fikrifdhl1/vehicle-svc/util"
	"github.com/jackc/pgx/v5"
)

type vehicleRepository struct {
	db DBConn
}

func NewVehicleRepository(database DBConn) VehicleRepository {
	return &vehicleRepository{
		db: database,
	}
}

// vehicle_type_id,license_number,brand,vehicle_name,created_by,created_at
func (r *vehicleRepository) Create(ctx context.Context, vehicle *domain.MsVehicle) error {
	query := util.QUERY_INSERT_VEHICLE

	_, err := r.db.Exec(ctx, query, vehicle.VehicleTypeId, vehicle.LicenseNumber, vehicle.Brand, vehicle.VehicleName, vehicle.CreatedBy, vehicle.CreatedAt)
	return err
}

func (r *vehicleRepository) GetById(ctx context.Context, id int64) (*domain.MsVehicle, error) {
	query := util.QUERY_VEHICLE_GET_BY_ID

	rows := r.db.QueryRow(ctx, query, id)
	result := domain.MsVehicle{}

	err := rows.Scan(&result.Id, &result.VehicleTypeId, &result.LicenseNumber, &result.Brand, &result.VehicleName, &result.CreatedBy, &result.CreatedAt, &result.UpdatedBy, &result.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (r *vehicleRepository) Find(ctx context.Context, column string, value string, page int, size int) ([]*domain.MsVehicle, error) {
	query := util.QUERY_VEHICLE
	limit := strconv.Itoa(size)
	offset := strconv.Itoa((page - 1) * size)
	var rows pgx.Rows
	var err error
	var result []*domain.MsVehicle
	if column == "" {
		query += ` LIMIT ` + limit + ` OFFSET ` + offset
		rows, err = r.db.Query(ctx, query)
	} else {
		query += ` WHERE ` + column + ` ILIKE '%' || $1 || '%' LIMIT ` + limit + ` OFFSET ` + offset
		rows, err = r.db.Query(ctx, query, value)
	}

	if err != nil {
		return nil, err
	}

	for rows.Next() {
		vehicle := domain.MsVehicle{}
		err = rows.Scan(&vehicle.Id, &vehicle.VehicleTypeId, &vehicle.LicenseNumber, &vehicle.Brand, &vehicle.VehicleName, &vehicle.CreatedBy, &vehicle.CreatedAt, &vehicle.UpdatedBy, &vehicle.UpdatedAt)
		if err != nil {
			return nil, err
		}

		result = append(result, &vehicle)
	}
	return result, nil
}

func (r *vehicleRepository) Update(ctx context.Context, vehicle *domain.MsVehicle) error {
	query := util.QUERY_UPDATE_VEHICLE
	_, err := r.db.Exec(ctx, query, vehicle.VehicleTypeId, vehicle.LicenseNumber, vehicle.Brand, vehicle.VehicleName, vehicle.UpdatedBy, vehicle.UpdatedAt, vehicle.Id)
	return err
}

func (r *vehicleRepository) Delete(ctx context.Context, id int64) error {
	query := util.QUERY_DELETE_VEHICLE
	_, err := r.db.Exec(ctx, query, id)
	return err
}
