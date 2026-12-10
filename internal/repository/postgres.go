package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPostgresPool(ctx context.Context, connString string) (*pgxpool.Pool, error) {
	dbPool, err := pgxpool.New(ctx, connString)
	if err != nil {
		return nil, err
	}
	err = dbPool.Ping(ctx)
	if err != nil {
		dbPool.Close()
		return nil, err
	}
	return dbPool, nil
}
