package util

var QUERY_INSERT_VEHICLE_TYPE = `INSERT INTO ms_vehicle_type(vehicle_type,created_at) VALUES ($1,$2)`
var QUERY_VEHICLE_TYPE_GET_BY_ID = `SELECT id,vehicle_type,created_at FROM ms_vehicle_type WHERE id = $1`
var QUERY_VEHICLE_TYPE = `SELECT id,vehicle_type,created_at FROM ms_vehicle_type`
var QUERY_INSERT_VEHICLE = `INSERT INTO ms_vehicle(vehicle_type_id,license_number,brand,vehicle_name,created_by,created_at) VALUES ($1,$2,$3,$4,$5,$6)`
var QUERY_VEHICLE_GET_BY_ID = `SELECT id,vehicle_type_id,license_number,brand,vehicle_name,created_by,created_at,updated_by,updated_at WHERE id = $1`
var QUERY_VEHICLE = `SELECT id,vehicle_type_id,license_number,brand,vehicle_name,created_by,created_at,updated_by,updated_at`
var QUERY_UPDATE_VEHICLE = `UPDATE ms_vehicle SET vehicle_type_id = $1,license_number = $2,brand = $3, vehicle_name = $4, updated_by = $5, updated_at = $6 WHERE id = $7`
var QUERY_DELETE_VEHICLE = `DELETE ms_vehicle WHERE id = $1`
