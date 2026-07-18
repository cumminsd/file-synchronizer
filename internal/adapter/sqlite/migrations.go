package sqlite

import (
	"database/sql"
	"fmt"
	"time"
)

// Migrations is a list of SQL strings that form the forward-only migrations.
var Migrations = []string{
	`
	CREATE TABLE catalog (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		sync_mode TEXT NOT NULL,
		case_sensitivity TEXT NOT NULL DEFAULT 'sensitive',
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE mapping (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		catalog_id INTEGER NOT NULL REFERENCES catalog(id) ON DELETE CASCADE,
		source_type TEXT NOT NULL,
		source_path TEXT NOT NULL,
		destination_type TEXT NOT NULL,
		destination_path TEXT NOT NULL,
		comparison_strategy TEXT NOT NULL
	);

	CREATE TABLE filter_rule (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		mapping_id INTEGER REFERENCES mapping(id) ON DELETE CASCADE,
		mode TEXT NOT NULL,
		pattern TEXT NOT NULL,
		kind TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		enabled INTEGER NOT NULL DEFAULT 1,
		sort_order INTEGER NOT NULL DEFAULT 0,
		CHECK (mapping_id IS NOT NULL OR mode = 'exclude')
	);

	CREATE TABLE file_state (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		mapping_id INTEGER NOT NULL REFERENCES mapping(id) ON DELETE CASCADE,
		side TEXT NOT NULL,
		relative_path TEXT NOT NULL,
		size_bytes INTEGER NOT NULL,
		last_modified DATETIME NOT NULL,
		checksum TEXT,
		synced_at DATETIME NOT NULL,
		UNIQUE(mapping_id, side, relative_path)
	);

	CREATE TABLE sync_log (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		catalog_id INTEGER NOT NULL REFERENCES catalog(id) ON DELETE CASCADE,
		started_at DATETIME NOT NULL,
		finished_at DATETIME,
		status TEXT NOT NULL,
		files_copied INTEGER NOT NULL DEFAULT 0,
		files_deleted INTEGER NOT NULL DEFAULT 0,
		files_ignored INTEGER NOT NULL DEFAULT 0,
		files_conflicted INTEGER NOT NULL DEFAULT 0,
		files_errored INTEGER NOT NULL DEFAULT 0
	);

	CREATE TABLE sync_log_entry (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		sync_log_id INTEGER NOT NULL REFERENCES sync_log(id) ON DELETE CASCADE,
		mapping_id INTEGER NOT NULL REFERENCES mapping(id) ON DELETE CASCADE,
		timestamp DATETIME NOT NULL,
		action TEXT NOT NULL,
		was_conflict INTEGER NOT NULL DEFAULT 0,
		file_path TEXT NOT NULL,
		detail TEXT NOT NULL DEFAULT ''
	);

	CREATE TABLE preview_item (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		preview_id TEXT NOT NULL,
		mapping_id INTEGER NOT NULL REFERENCES mapping(id) ON DELETE CASCADE,
		relative_path TEXT NOT NULL,
		status TEXT NOT NULL,
		proposed_action TEXT NOT NULL,
		chosen_action TEXT NOT NULL,
		size_bytes INTEGER NOT NULL,
		source_modified DATETIME,
		destination_modified DATETIME,
		detail TEXT NOT NULL DEFAULT ''
	);
	`,
	`
	ALTER TABLE sync_log ADD COLUMN error_message TEXT NOT NULL DEFAULT '';
	`,
	`
	CREATE TABLE app_setting (
		key TEXT PRIMARY KEY,
		value TEXT NOT NULL,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	`,
	`
	ALTER TABLE mapping ADD COLUMN name TEXT NOT NULL DEFAULT 'Unnamed Mapping';
	`,
	`
	ALTER TABLE filter_rule ADD COLUMN catalog_id INTEGER REFERENCES catalog(id) ON DELETE CASCADE;
	`,
	`
	ALTER TABLE preview_item ADD COLUMN source_size_bytes INTEGER NOT NULL DEFAULT 0;
	ALTER TABLE preview_item ADD COLUMN destination_size_bytes INTEGER NOT NULL DEFAULT 0;
	`,
	`
	ALTER TABLE mapping ADD COLUMN is_active INTEGER NOT NULL DEFAULT 1;
	`,
	`
	ALTER TABLE mapping ADD COLUMN sort_order INTEGER NOT NULL DEFAULT 0;
	`,
	`
	CREATE INDEX IF NOT EXISTS idx_mapping_catalog_id ON mapping(catalog_id);
	CREATE INDEX IF NOT EXISTS idx_filter_rule_mapping_id ON filter_rule(mapping_id);
	CREATE INDEX IF NOT EXISTS idx_filter_rule_catalog_id ON filter_rule(catalog_id);
	CREATE INDEX IF NOT EXISTS idx_file_state_mapping_id ON file_state(mapping_id);
	CREATE INDEX IF NOT EXISTS idx_sync_log_catalog_id ON sync_log(catalog_id);
	CREATE INDEX IF NOT EXISTS idx_sync_log_entry_sync_log_id ON sync_log_entry(sync_log_id);
	CREATE INDEX IF NOT EXISTS idx_preview_item_mapping_id ON preview_item(mapping_id);
	`,
}

// Migrate checks the schema_migrations table and runs pending migrations.
func Migrate(db *sql.DB) error {
	// Ensure the schema_migrations table exists
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version INTEGER PRIMARY KEY,
			applied_at DATETIME NOT NULL
		);
	`)
	if err != nil {
		return fmt.Errorf("failed to create schema_migrations table: %w", err)
	}

	var currentVersion int
	err = db.QueryRow("SELECT COALESCE(MAX(version), 0) FROM schema_migrations").Scan(&currentVersion)
	if err != nil {
		return fmt.Errorf("failed to read current migration version: %w", err)
	}

	for i, migration := range Migrations {
		version := i + 1
		if version <= currentVersion {
			continue // already applied
		}

		// Apply the migration in a transaction
		tx, err := db.Begin()
		if err != nil {
			return fmt.Errorf("failed to begin transaction for migration %d: %w", version, err)
		}

		if _, err := tx.Exec(migration); err != nil {
			tx.Rollback() //nolint:errcheck
			return fmt.Errorf("failed to execute migration %d: %w", version, err)
		}

		if _, err := tx.Exec("INSERT INTO schema_migrations (version, applied_at) VALUES (?, ?)", version, time.Now().UTC()); err != nil {
			tx.Rollback() //nolint:errcheck
			return fmt.Errorf("failed to record migration %d: %w", version, err)
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf("failed to commit migration %d: %w", version, err)
		}
	}

	return nil
}
