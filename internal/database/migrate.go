package database

import (
	"database/sql"
	"fmt"
)

func RunMigrations(db *sql.DB) error {
	migration := `
	CREATE EXTENSION IF NOT EXISTS "pgcrypto";

	CREATE TABLE IF NOT EXISTS products (
		id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
		name        TEXT         NOT NULL,
		description TEXT         NOT NULL DEFAULT '',
		price       NUMERIC(10,2) NOT NULL CHECK (price >= 0),
		stock       INTEGER      NOT NULL DEFAULT 0 CHECK (stock >= 0),
		created_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
		updated_at  TIMESTAMPTZ  NOT NULL DEFAULT now()
	);

	CREATE INDEX IF NOT EXISTS idx_products_name ON products (name);`

	if _, err := db.Exec(migration); err != nil {
		return fmt.Errorf("run migration: %w", err)
	}

	return nil
}
