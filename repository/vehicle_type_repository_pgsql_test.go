package repository_test

import (
	"context"
	"database/sql"
	"regexp"
	"testing"
	"time"

	"github.com/fikrifdhl1/vehicle-svc/domain"
	"github.com/fikrifdhl1/vehicle-svc/repository"
	"github.com/fikrifdhl1/vehicle-svc/util"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pashagolub/pgxmock/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var createModel = &domain.MsVehicleType{
	Id:          1,
	VehicleType: "Car",
	CreatedAt:   time.Now(),
}

var createModel2 = &domain.MsVehicleType{
	Id:          2,
	VehicleType: "Bike",
	CreatedAt:   time.Now(),
}

func TestCreateVehicleType(t *testing.T) {
	mock, err := pgxmock.NewConn()
	assert.NoError(t, err)

	defer mock.Close(context.Background())

	repo := repository.NewVehicleTypeRepository(mock)
	query := util.QUERY_INSERT_VEHICLE_TYPE
	mock.ExpectExec(regexp.QuoteMeta(query)).
		WithArgs(createModel.VehicleType, createModel.CreatedAt).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))

	err = repo.Create(t.Context(), createModel)
	require.NoError(t, err)
}

func TestCreateVehicleType_AlreadyExists(t *testing.T) {
	mock, err := pgxmock.NewConn()
	assert.NoError(t, err)

	defer mock.Close(context.Background())

	repo := repository.NewVehicleTypeRepository(mock)
	query := util.QUERY_INSERT_VEHICLE_TYPE

	mock.ExpectExec(regexp.QuoteMeta(query)).
		WithArgs(createModel.VehicleType, createModel.CreatedAt).
		WillReturnError(&pgconn.PgError{
			Code:    "23505",
			Message: "duplicate key value violates unique constraint \"vehicle_type\"",
		})

	err = repo.Create(t.Context(), createModel)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "vehicle_type")
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetVehicleTypeById(t *testing.T) {
	mock, err := pgxmock.NewConn()
	require.NoError(t, err)

	defer mock.Close(context.Background())

	repo := repository.NewVehicleTypeRepository(mock)
	query := util.QUERY_VEHICLE_TYPE_GET_BY_ID

	expectedResult := pgxmock.NewRows([]string{
		"id", "vehicle_type", "created_at",
	}).AddRow(
		createModel.Id,
		createModel.VehicleType,
		createModel.CreatedAt,
	)

	mock.ExpectQuery(regexp.QuoteMeta(query)).
		WithArgs(createModel.Id).
		WillReturnRows(expectedResult)

	result, err := repo.GetById(t.Context(), createModel.Id)
	require.NoError(t, err)

	assert.Equal(t, createModel.Id, result.Id)
	assert.Equal(t, createModel.VehicleType, result.VehicleType)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetVehicleTypeById_NotFound(t *testing.T) {
	mock, err := pgxmock.NewConn()
	require.NoError(t, err)
	defer mock.Close(context.Background())

	query := util.QUERY_VEHICLE_TYPE_GET_BY_ID
	repo := repository.NewVehicleTypeRepository(mock)

	mock.ExpectQuery(regexp.QuoteMeta(query)).
		WithArgs(createModel.Id).
		WillReturnError(sql.ErrNoRows)

	_, err = repo.GetById(t.Context(), createModel.Id)

	require.Error(t, err)
	assert.Equal(t, sql.ErrNoRows, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestFindVehicleType(t *testing.T) {
	mock, err := pgxmock.NewConn()
	require.NoError(t, err)
	defer mock.Close(context.Background())

	repo := repository.NewVehicleTypeRepository(mock)

	expectedResult := pgxmock.NewRows([]string{
		"id", "vehicle_type", "created_at",
	}).AddRow(createModel.Id, createModel.VehicleType, createModel.CreatedAt).
		AddRow(createModel2.Id, createModel2.VehicleType, createModel2.CreatedAt)

	query := util.QUERY_VEHICLE_TYPE + ` LIMIT 10 OFFSET 0`
	mock.ExpectQuery(query).
		WillReturnRows(expectedResult)

	result, err := repo.Find(t.Context(), "", "", 1, 10)
	require.NoError(t, err)
	require.Len(t, result, 2)

	assert.Equal(t, createModel.VehicleType, result[0].VehicleType)
	assert.Equal(t, createModel2.VehicleType, result[1].VehicleType)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestFindVehicleType_SearchVehicleType(t *testing.T) {
	mock, err := pgxmock.NewConn()
	require.NoError(t, err)
	defer mock.Close(context.Background())

	expectedResult := pgxmock.NewRows([]string{
		"id", "vehicle_type", "created_at",
	}).AddRow(createModel2.Id, createModel2.VehicleType, createModel2.CreatedAt)

	repo := repository.NewVehicleTypeRepository(mock)
	query := util.QUERY_VEHICLE_TYPE + ` WHERE vehicle_type ILIKE '%' || $1 || '%' LIMIT 10 OFFSET 0`
	mock.ExpectQuery(query).
		WithArgs(createModel2.VehicleType).
		WillReturnRows(expectedResult)

	result, err := repo.Find(t.Context(), "vehicle_type", createModel2.VehicleType, 1, 10)
	require.NoError(t, err)
	require.Len(t, result, 1)

	assert.Equal(t, createModel2.Id, result[0].Id)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestFindVehicleType_Pagination(t *testing.T) {
	mock, err := pgxmock.NewConn()
	require.NoError(t, err)
	defer mock.Close(context.Background())

	query := util.QUERY_VEHICLE_TYPE + ` LIMIT 2 OFFSET 0`
	repo := repository.NewVehicleTypeRepository(mock)

	expectedResult := pgxmock.NewRows([]string{
		"id", "vehicle_type", "created_at",
	}).AddRow(createModel.Id, createModel.VehicleType, createModel.CreatedAt).
		AddRow(createModel2.Id, createModel.VehicleType, createModel.CreatedAt)

	mock.ExpectQuery(query).
		WillReturnRows(expectedResult)

	result, err := repo.Find(t.Context(), "", "", 1, 2)
	require.NoError(t, err)
	require.Len(t, result, 2)

	assert.Equal(t, createModel.Id, result[0].Id)
	assert.Equal(t, createModel2.Id, result[1].Id)
	assert.NoError(t, mock.ExpectationsWereMet())
}
