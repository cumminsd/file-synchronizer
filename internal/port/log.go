package port

import "time"

type SyncLog struct {
	ID             int64
	CatalogID      int64
	StartedAt      time.Time
	FinishedAt     *time.Time
	Status         string
	FilesCopied    int
	FilesDeleted   int
	FilesIgnored   int
	FilesConflicted int
	FilesErrored   int
	ErrorMessage   string
}

type SyncLogEntry struct {
	ID          int64
	SyncLogID   int64
	MappingID   int64
	Timestamp   time.Time
	Action      string
	WasConflict bool
	FilePath    string
	Detail      string
}

type LogPort interface {
	CreateSyncLog(log SyncLog) (int64, error)
	UpdateSyncLog(log SyncLog) error
	WriteLogEntry(entry SyncLogEntry) error
	
	GetSyncLogs(catalogID int64, limit int) ([]SyncLog, error)
	GetSyncLogEntries(syncLogID int64, offset, limit int) ([]SyncLogEntry, error)
	
	PruneOldLogs(catalogID int64, keepCount int) error
}
