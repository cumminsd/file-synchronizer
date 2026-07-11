package sqlite

import (
	"database/sql"
	"time"

	"synchronizer/internal/port"
)

type LogAdapter struct {
	db *sql.DB
}

func NewLogAdapter(db *sql.DB) *LogAdapter {
	return &LogAdapter{db: db}
}

func (a *LogAdapter) CreateSyncLog(log port.SyncLog) (int64, error) {
	query := `INSERT INTO sync_log (catalog_id, started_at, status, files_copied, files_deleted, files_ignored, files_conflicted, files_errored, error_message)
	          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	
	startedAt := log.StartedAt.Format(time.RFC3339)
	
	res, err := a.db.Exec(query, log.CatalogID, startedAt, log.Status, log.FilesCopied, log.FilesDeleted, log.FilesIgnored, log.FilesConflicted, log.FilesErrored, log.ErrorMessage)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (a *LogAdapter) UpdateSyncLog(log port.SyncLog) error {
	query := `UPDATE sync_log 
	          SET finished_at = ?, status = ?, files_copied = ?, files_deleted = ?, files_ignored = ?, files_conflicted = ?, files_errored = ?, error_message = ?
	          WHERE id = ?`
	
	var finishedAt *string
	if log.FinishedAt != nil {
		f := log.FinishedAt.Format(time.RFC3339)
		finishedAt = &f
	}
	
	_, err := a.db.Exec(query, finishedAt, log.Status, log.FilesCopied, log.FilesDeleted, log.FilesIgnored, log.FilesConflicted, log.FilesErrored, log.ErrorMessage, log.ID)
	return err
}

func (a *LogAdapter) WriteLogEntry(entry port.SyncLogEntry) error {
	query := `INSERT INTO sync_log_entry (sync_log_id, mapping_id, timestamp, action, was_conflict, file_path, detail)
	          VALUES (?, ?, ?, ?, ?, ?, ?)`
	
	timestamp := entry.Timestamp.Format(time.RFC3339)
	wasConflict := 0
	if entry.WasConflict {
		wasConflict = 1
	}
	
	_, err := a.db.Exec(query, entry.SyncLogID, entry.MappingID, timestamp, entry.Action, wasConflict, entry.FilePath, entry.Detail)
	return err
}

func (a *LogAdapter) GetSyncLogs(catalogID int64, limit int) ([]port.SyncLog, error) {
	query := `SELECT id, catalog_id, started_at, finished_at, status, files_copied, files_deleted, files_ignored, files_conflicted, files_errored, error_message 
	          FROM sync_log 
	          WHERE catalog_id = ? 
	          ORDER BY started_at DESC LIMIT ?`
	
	rows, err := a.db.Query(query, catalogID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close() //nolint:errcheck

	var logs []port.SyncLog
	for rows.Next() {
		var l port.SyncLog
		var startedAt string
		var finishedAt sql.NullString
		
		err := rows.Scan(&l.ID, &l.CatalogID, &startedAt, &finishedAt, &l.Status, &l.FilesCopied, &l.FilesDeleted, &l.FilesIgnored, &l.FilesConflicted, &l.FilesErrored, &l.ErrorMessage)
		if err != nil {
			return nil, err
		}
		
		l.StartedAt, _ = time.Parse(time.RFC3339, startedAt)
		if finishedAt.Valid {
			t, _ := time.Parse(time.RFC3339, finishedAt.String)
			l.FinishedAt = &t
		}
		
		logs = append(logs, l)
	}
	return logs, nil
}

func (a *LogAdapter) GetSyncLogEntries(syncLogID int64, offset, limit int) ([]port.SyncLogEntry, error) {
	query := `SELECT id, sync_log_id, mapping_id, timestamp, action, was_conflict, file_path, detail 
	          FROM sync_log_entry 
	          WHERE sync_log_id = ? 
	          ORDER BY timestamp ASC LIMIT ? OFFSET ?`
	
	rows, err := a.db.Query(query, syncLogID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close() //nolint:errcheck

	var entries []port.SyncLogEntry
	for rows.Next() {
		var e port.SyncLogEntry
		var timestamp string
		var wasConflict int
		
		err := rows.Scan(&e.ID, &e.SyncLogID, &e.MappingID, &timestamp, &e.Action, &wasConflict, &e.FilePath, &e.Detail)
		if err != nil {
			return nil, err
		}
		
		e.Timestamp, _ = time.Parse(time.RFC3339, timestamp)
		e.WasConflict = wasConflict == 1
		
		entries = append(entries, e)
	}
	return entries, nil
}

func (a *LogAdapter) PruneOldLogs(catalogID int64, keepCount int) error {
	// First, find the logs to delete by keeping the top N logs
	query := `DELETE FROM sync_log WHERE catalog_id = ? AND id NOT IN (
		SELECT id FROM sync_log WHERE catalog_id = ? ORDER BY started_at DESC LIMIT ?
	)`
	
	_, err := a.db.Exec(query, catalogID, catalogID, keepCount)
	return err
}
