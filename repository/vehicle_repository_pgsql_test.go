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

var createModelVehicle = domain.MsVehicle{
	Id:            1,
	VehicleTypeId: 1,
	LicenseNumber: "TEST123",
	Brand:         "Toyota",
	VehicleName:   "Yaris",
	CreatedBy:     "TEST",
	CreatedAt:     time.Now(),
	UpdatedBy:     "TEST",
	UpdatedAt:     time.Now(),
}

var createModelVehicle2 = domain.MsVehicle{
	Id:            2,
	VehicleTypeId: 1,
	LicenseNumber: "B102LW",
	Brand:         "Honda",
	VehicleName:   "FAST",
	CreatedBy:     "TEST",
	CreatedAt:     time.Now(),
	UpdatedBy:     "TEST",
	UpdatedAt:     time.Now(),
}

func TestCreateVehicle(t *testing.T) {
	mock, err := pgxmock.NewConn()
	require.NoError(t, err)
	defer mock.Close(context.Background())

	query := util.QUERY_INSERT_VEHICLE
	repo := repository.NewVehicleRepository(mock)

	mock.ExpectExec(regexp.QuoteMeta(query)).
		WithArgs(createModelVehicle.VehicleTypeId, createModelVehicle.LicenseNumber, createModelVehicle.Brand, createModelVehicle.VehicleName, createModelVehicle.CreatedBy, createModelVehicle.CreatedAt).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))

	err = repo.Create(t.Context(), &createModelVehicle)
	require.NoError(t, err)
}

func TestCreateVehicle_DuplicateLicenseNumber(t *testing.T) {
	mock, err := pgxmock.NewConn()
	require.NoError(t, err)
	defer mock.Close(context.Background())

	query := util.QUERY_INSERT_VEHICLE
	repo := repository.NewVehicleRepository(mock)

	mock.ExpectExec(regexp.QuoteMeta(query)).
		WithArgs(createModelVehicle.VehicleTypeId, createModelVehicle.LicenseNumber, createModelVehicle.Brand, createModelVehicle.VehicleName, createModelVehicle.CreatedBy, createModelVehicle.CreatedAt).
		WillReturnError(&pgconn.PgError{
			Code:    "23505",
			Message: "duplicate key value violates unique constraint \"license_number\"",
		})

	err = repo.Create(t.Context(), &createModelVehicle)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "license_number")
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetVehicleById(t *testing.T) {
	mock, err := pgxmock.NewConn()
	require.NoError(t, err)
	defer mock.Close(context.Background())

	query := util.QUERY_VEHICLE_GET_BY_ID
	repo := repository.NewVehicleRepository(mock)

	expectedResult := pgxmock.NewRows([]string{
		"id", "vehicle_type_id", "license_number", "brand", "vehicle_name", "created_by", "created_at", "updated_by", "updated_at",
	}).AddRow(createModelVehicle.Id, createModelVehicle.VehicleTypeId, createModelVehicle.LicenseNumber, createModelVehicle.Brand, createModelVehicle.VehicleName, createModelVehicle.CreatedBy, createModelVehicle.CreatedAt, createModelVehicle.UpdatedBy, createModelVehicle.UpdatedAt)

	mock.ExpectQuery(regexp.QuoteMeta(query)).
		WithArgs(createModelVehicle.Id).
		WillReturnRows(expectedResult)

	result, err := repo.GetById(t.Context(), createModelVehicle.Id)
	require.NoError(t, err)

	assert.Equal(t, result.Id, createModelVehicle.Id)
	assert.Equal(t, result.LicenseNumber, createModelVehicle.LicenseNumber)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestGetVehicleById_NotFound(t *testing.T) {
	mock, err := pgxmock.NewConn()
	require.NoError(t, err)
	defer mock.Close(context.Background())

	query := util.QUERY_VEHICLE_GET_BY_ID
	repo := repository.NewVehicleRepository(mock)

	mock.ExpectQuery(regexp.QuoteMeta(query)).
		WithArgs(createModelVehicle.Id).
		WillReturnError(sql.ErrNoRows)

	_, err = repo.GetById(t.Context(), createModelVehicle.Id)

	require.Error(t, err)
	assert.Equal(t, sql.ErrNoRows, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestUpdateVehicle(t *testing.T) {
	mock, err := pgxmock.NewConn()
	require.NoError(t, err)
	defer mock.Close(context.Background())

	query := util.QUERY_UPDATE_VEHICLE
	repo := repository.NewVehicleRepository(mock)

	mock.ExpectExec(regexp.QuoteMeta(query)).
		WithArgs(createModelVehicle.VehicleTypeId, createModelVehicle.LicenseNumber, createModelVehicle.Brand, createModelVehicle.VehicleName, createModelVehicle.UpdatedBy, createModelVehicle.UpdatedAt, createModelVehicle.Id).
		WillReturnResult(pgxmock.NewResult("UPDATE", 1))

	err = repo.Update(t.Context(), &createModelVehicle)
	require.NoError(t, err)
}

func TestDeleteVehicle(t *testing.T) {
	mock, err := pgxmock.NewConn()
	require.NoError(t, err)
	defer mock.Close(context.Background())

	query := util.QUERY_DELETE_VEHICLE
	repo := repository.NewVehicleRepository(mock)

	mock.ExpectExec(regexp.QuoteMeta(query)).
		WithArgs(createModelVehicle.Id).
		WillReturnResult(pgxmock.NewResult("DELETE", 1))

	err = repo.Delete(t.Context(), createModelVehicle.Id)
	require.NoError(t, err)
}

func TestFindVehicle(t *testing.T) {
	mock, err := pgxmock.NewConn()
	require.NoError(t, err)
	defer mock.Close(context.Background())

	query := util.QUERY_VEHICLE + ` LIMIT 2 OFFSET 0`
	repo := repository.NewVehicleRepository(mock)

	expectedResult := pgxmock.NewRows([]string{
		"id", "vehicle_type_id", "license_number", "brand", "vehicle_name", "created_by", "created_at", "updated_by", "updated_at",
	}).AddRow(createModelVehicle.Id, createModelVehicle.VehicleTypeId, createModelVehicle.LicenseNumber, createModelVehicle.Brand, createModelVehicle.VehicleName, createModelVehicle.CreatedBy, createModelVehicle.CreatedAt, createModelVehicle.UpdatedBy, createModelVehicle.UpdatedAt).
		AddRow(createModelVehicle2.Id, createModelVehicle2.VehicleTypeId, createModelVehicle2.LicenseNumber, createModelVehicle2.Brand, createModelVehicle2.VehicleName, createModelVehicle2.CreatedBy, createModelVehicle2.CreatedAt, createModelVehicle2.UpdatedBy, createModelVehicle2.UpdatedAt)

	mock.ExpectQuery(query).
		WillReturnRows(expectedResult)

	result, err := repo.Find(t.Context(), "", "", 1, 2)
	require.NoError(t, err)
	require.Len(t, result, 2)

	assert.Equal(t, result[0].LicenseNumber, createModelVehicle.LicenseNumber)
	assert.Equal(t, result[1].LicenseNumber, createModelVehicle2.LicenseNumber)
	assert.NoError(t, mock.ExpectationsWereMet())
}

func TestFindVehicle_WithFilter(t *testing.T) {
	mock, err := pgxmock.NewConn()
	require.NoError(t, err)
	defer mock.Close(context.Background())

	query := util.QUERY_VEHICLE + ` WHERE license_number ILIKE '%' || $1 || '%' LIMIT 1 OFFSET 0`
	repo := repository.NewVehicleRepository(mock)

	expectedResult := pgxmock.NewRows([]string{
		"id", "vehicle_type_id", "license_number", "brand", "vehicle_name", "created_by", "created_at", "updated_by", "updated_at",
	}).AddRow(createModelVehicle.Id, createModelVehicle.VehicleTypeId, createModelVehicle.LicenseNumber, createModelVehicle.Brand, createModelVehicle.VehicleName, createModelVehicle.CreatedBy, createModelVehicle.CreatedAt, createModelVehicle.UpdatedBy, createModelVehicle.UpdatedAt)

	mock.ExpectQuery(query).
		WithArgs(createModelVehicle.LicenseNumber).
		WillReturnRows(expectedResult)

	result, err := repo.Find(t.Context(), "license_number", createModelVehicle.LicenseNumber, 1, 1)
	require.NoError(t, err)
	require.Len(t, result, 1)

	assert.Equal(t, result[0].LicenseNumber, createModelVehicle.LicenseNumber)
	assert.NoError(t, mock.ExpectationsWereMet())
}
