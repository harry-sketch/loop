package db

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func Connect(dbUrl string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dbUrl)

	if err != nil {
		return nil, fmt.Errorf("sql.open: %w", err)
	}

	db.SetMaxIdleConns(25)
	db.SetMaxOpenConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	context, cancel := context.WithTimeout(context.Background(), 5*time.Second)

	defer cancel()

	contextErr := db.PingContext(context)

	if contextErr != nil {
		return nil, fmt.Errorf("db.ping %w", contextErr)
	}

	return db, nil

}
