package repository

import (
	"context"
	"strconv"

	"github.com/fikrifdhl1/vehicle-svc/domain"
	"github.com/fikrifdhl1/vehicle-svc/util"
	"github.com/jackc/pgx/v5"
)

type vehicleTypeRepository struct {
	db DBConn
}

func NewVehicleTypeRepository(database DBConn) VehicleTypeRepository {
	return &vehicleTypeRepository{
		db: database,
	}
}

func (v *vehicleTypeRepository) Create(ctx context.Context, vehicleType *domain.MsVehicleType) error {
	query := util.QUERY_INSERT_VEHICLE_TYPE
	_, err := v.db.Exec(ctx, query, vehicleType.VehicleType, vehicleType.CreatedAt)
	return err
}

func (v *vehicleTypeRepository) GetById(ctx context.Context, id int64) (*domain.MsVehicleType, error) {
	query := util.QUERY_VEHICLE_TYPE_GET_BY_ID
	row := v.db.QueryRow(ctx, query, id)

	vehicleType := domain.MsVehicleType{}
	err := row.Scan(&vehicleType.Id, &vehicleType.VehicleType, &vehicleType.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &vehicleType, nil
}

func (v *vehicleTypeRepository) Find(ctx context.Context, column string, value string, page int, size int) ([]*domain.MsVehicleType, error) {
	query := util.QUERY_VEHICLE_TYPE
	var rows pgx.Rows
	var err error
	limit := strconv.Itoa(size)
	offset := strconv.Itoa((page - 1) * size)
	if column == "" {
		query += ` LIMIT ` + limit + ` OFFSET ` + offset
		rows, err = v.db.Query(ctx, query)
	} else {
		query += ` WHERE ` + column + ` ILIKE '%' || $1 || '%'`
		query += ` LIMIT ` + limit + ` OFFSET ` + offset
		rows, err = v.db.Query(ctx, query, value)
	}

	if err != nil {
		return nil, err
	}

	vehicles := []*domain.MsVehicleType{}
	for rows.Next() {
		vehicle := domain.MsVehicleType{}
		err := rows.Scan(&vehicle.Id, &vehicle.VehicleType, &vehicle.CreatedAt)
		if err != nil {
			return nil, err
		}
		vehicles = append(vehicles, &vehicle)
	}

	return vehicles, nil
}
