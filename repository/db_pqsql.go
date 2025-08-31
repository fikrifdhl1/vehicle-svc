package repository

import (
	"context"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
)

type PgsqlConnector struct{}

func (r *PgsqlConnector) GetConnection(ctx context.Context) (*pgx.Conn, error) {
	addr := os.Getenv("DATABASE_URL_VEHICLE")
	if addr == "" {
		return nil, fmt.Errorf("Database url empty")
	}

	conn, err := pgx.Connect(ctx, addr)
	if err != nil {
		return nil, err
	}
	return conn, nil
}
