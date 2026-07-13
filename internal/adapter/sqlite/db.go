package sqlite

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

// Open initializes the SQLite database connection, ensuring WAL mode and foreign keys are enabled.
func Open(dbPath string) (*sql.DB, error) {
	// Enable foreign keys at the driver level
	dsn := dbPath
	if len(dsn) > 0 {
		hasQ := false
		for _, c := range dsn {
			if c == '?' {
				hasQ = true
				break
			}
		}
		if hasQ {
			dsn += "&_fk=1"
		} else {
			dsn += "?_fk=1"
		}
	}
	
	// Open the database
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Enable WAL mode
	if _, err := db.Exec("PRAGMA journal_mode = WAL;"); err != nil {
		db.Close() //nolint:errcheck
		return nil, fmt.Errorf("failed to enable WAL mode: %w", err)
	}

	return db, nil
}
