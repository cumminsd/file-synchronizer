package sqlite_test

import (
	"testing"
	"time"

	"synchronizer/internal/adapter/sqlite"
	"synchronizer/internal/port"
)

func TestLogAdapter_SyncLogLifecycle(t *testing.T) {
	// Re-use the in-memory db setup
	db, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory db: %v", err)
	}
	defer db.Close() //nolint:errcheck
	if err := sqlite.Migrate(db); err != nil {
		t.Fatalf("failed to migrate in-memory db: %v", err)
	}

	stateAdapter := sqlite.NewStateAdapter(db)
	logAdapter := sqlite.NewLogAdapter(db)

	// We need a catalog and mapping to satisfy foreign keys
	catID, _ := stateAdapter.CreateCatalog(port.Catalog{Name: "Cat", SyncMode: "two_way", CaseSensitivity: "sensitive"})
	mapID, _ := stateAdapter.CreateMapping(port.Mapping{
		CatalogID:          catID,
		SourceType:         "local",
		SourcePath:         "/a",
		DestinationType:    "local",
		DestinationPath:    "/b",
		ComparisonStrategy: "size",
	})

	now := time.Now().UTC().Truncate(time.Second)

	// 1. Create SyncLog
	syncLog := port.SyncLog{
		CatalogID: catID,
		StartedAt: now,
		Status:    "running",
	}

	logID, err := logAdapter.CreateSyncLog(syncLog)
	if err != nil {
		t.Fatalf("CreateSyncLog failed: %v", err)
	}
	if logID == 0 {
		t.Fatalf("expected non-zero id, got 0")
	}

	// 2. Write Log Entry
	entry := port.SyncLogEntry{
		SyncLogID:   logID,
		MappingID:   mapID,
		Timestamp:   now,
		Action:      "copy_to_dest",
		WasConflict: false,
		FilePath:    "test.txt",
		Detail:      "success",
	}
	if err := logAdapter.WriteLogEntry(entry); err != nil {
		t.Fatalf("WriteLogEntry failed: %v", err)
	}

	// 3. Update SyncLog
	finished := now.Add(1 * time.Minute)
	syncLog.ID = logID
	syncLog.FinishedAt = &finished
	syncLog.Status = "success"
	syncLog.FilesCopied = 1

	if err := logAdapter.UpdateSyncLog(syncLog); err != nil {
		t.Fatalf("UpdateSyncLog failed: %v", err)
	}

	// 4. Retrieve Logs
	logs, err := logAdapter.GetSyncLogs(catID, 10)
	if err != nil {
		t.Fatalf("GetSyncLogs failed: %v", err)
	}
	if len(logs) != 1 {
		t.Fatalf("expected 1 log, got %d", len(logs))
	}
	if logs[0].Status != "success" || logs[0].FilesCopied != 1 {
		t.Errorf("expected success and 1 file copied, got %v", logs[0])
	}

	// 5. Retrieve Entries
	entries, err := logAdapter.GetSyncLogEntries(logID, 0, 10)
	if err != nil {
		t.Fatalf("GetSyncLogEntries failed: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	if entries[0].FilePath != "test.txt" {
		t.Errorf("expected test.txt, got %s", entries[0].FilePath)
	}

	// 6. Prune Old Logs
	if err := logAdapter.PruneOldLogs(catID, 0); err != nil { // keep 0
		t.Fatalf("PruneOldLogs failed: %v", err)
	}
	logsAfterPrune, _ := logAdapter.GetSyncLogs(catID, 10)
	if len(logsAfterPrune) != 0 {
		t.Errorf("expected 0 logs after pruning, got %d", len(logsAfterPrune))
	}
}
