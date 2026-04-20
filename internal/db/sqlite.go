package db

import (
	"database/sql"
	_ "embed"
	"fmt"
	"strings"

	_ "modernc.org/sqlite"
)

//go:embed migrations/schema.sql
var schema string

func Init(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dbPath+"?_pragma=foreign_keys(1)")
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	if err = db.Ping(); err != nil {
		return nil, fmt.Errorf("ping db: %w", err)
	}

	if _, err = db.Exec(schema); err != nil {
		return nil, fmt.Errorf("apply schema: %w", err)
	}

	if err = migrate(db); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}

	return db, nil
}

// migrate applies incremental ALTER TABLE statements for existing databases.
// It ignores "already has a column" errors so it is safe to run on every start.
func migrate(db *sql.DB) error {
	alterations := []string{
		`ALTER TABLE Users ADD COLUMN provider    TEXT NOT NULL DEFAULT 'local'`,
		`ALTER TABLE Users ADD COLUMN provider_id TEXT NOT NULL DEFAULT ''`,
	}
	for _, stmt := range alterations {
		if _, err := db.Exec(stmt); err != nil {
			if !strings.Contains(err.Error(), "duplicate column name") {
				return err
			}
		}
	}
	return nil
}
