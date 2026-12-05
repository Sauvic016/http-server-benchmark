package main

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
)

func createPool() (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(os.Getenv("DATABASE_URL"))
	if err != nil {
		return nil, err
	}
	config.MaxConns = 20
	return pgxpool.NewWithConfig(context.Background(), config)
}

func initializeDatabase(pool *pgxpool.Pool) error {
	schema, err := os.ReadFile("schema.sql")
	if err != nil {
		return err
	}

	_, err = pool.Exec(
		context.Background(),
		string(schema),
	)

	return err
}
