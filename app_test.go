package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"synchronizer/internal/adapter/sqlite"
	"synchronizer/internal/adapter/storage"
	"synchronizer/internal/engine"
	"synchronizer/internal/port"
)

func setupTestApp(t *testing.T) (*App, *sqlite.StateAdapter, *sqlite.LogAdapter) {
	db, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory db: %v", err)
	}
	
	if err := sqlite.Migrate(db); err != nil {
		t.Fatalf("migration failed: %v", err)
	}

	statePort := sqlite.NewStateAdapter(db)
	logPort := sqlite.NewLogAdapter(db)
	syncEngine := engine.NewSyncEngine(statePort)
	storageFactory := storage.NewDefaultStorageFactory()

	app := NewApp(statePort, logPort, syncEngine, storageFactory)
	app.isTest = true
	app.startup(context.Background())

	return app, statePort, logPort
}

func TestApp_RunScan_NoMappings(t *testing.T) {
	app, statePort, _ := setupTestApp(t)

	// Create catalog
	catID, err := statePort.CreateCatalog(port.Catalog{
		Name:     "Test Cat",
		SyncMode: "mirror",
	})
	if err != nil {
		t.Fatalf("failed to create catalog: %v", err)
	}

	// Run scan without mappings
	_, err = app.RunScan(catID)
	if err == nil {
		t.Errorf("expected error when running scan without mappings")
	}
}

func TestApp_RunScanAndSync(t *testing.T) {
	app, statePort, logPort := setupTestApp(t)

	// Create catalog
	catID, err := statePort.CreateCatalog(port.Catalog{
		Name:     "Test Cat",
		SyncMode: "mirror",
	})
	if err != nil {
		t.Fatalf("failed to create catalog: %v", err)
	}

	sourcePath := t.TempDir()
	destPath := t.TempDir()
	
	// Create a dummy file in source so Scan finds an item
	if err := os.WriteFile(filepath.Join(sourcePath, "test.txt"), []byte("hello"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// Create mapping
	_, err = statePort.CreateMapping(port.Mapping{
		CatalogID:          catID,
		SourceType:         "local",
		SourcePath:         sourcePath,
		DestinationType:    "local",
		DestinationPath:    destPath,
		ComparisonStrategy: "size_and_date",
	})
	if err != nil {
		t.Fatalf("failed to create mapping: %v", err)
	}

	// 1. Run Scan
	sessionID, err := app.RunScan(catID)
	if err != nil {
		t.Fatalf("RunScan failed: %v", err)
	}
	if sessionID == "" {
		t.Fatalf("expected non-empty sessionID")
	}

	// 2. Get Scan Results
	results, err := app.GetScanResults(sessionID)
	if err != nil {
		t.Fatalf("GetScanResults failed: %v", err)
	}
	// For 1 item, results should be 1
	if len(results) != 1 {
		t.Errorf("expected 1 result, got %d", len(results))
	}

	// 3. Sync Dry Run
	summary, err := app.Sync(sessionID, true)
	if err != nil {
		t.Fatalf("Sync (dry run) failed: %v", err)
	}
	if summary.Status != "success" {
		t.Errorf("unexpected status: %s", summary.Status)
	}

	// Verify log was created for dry run
	logs, err := logPort.GetSyncLogs(catID, 10)
	if err != nil {
		t.Fatalf("GetSyncLogs failed: %v", err)
	}
	if len(logs) != 1 {
		t.Fatalf("expected 1 log entry, got %d", len(logs))
	}
	if logs[0].Status != "success" {
		t.Errorf("expected status 'success', got '%s'", logs[0].Status)
	}

	// 4. Cleaned up cache?
	_, err = app.GetScanResults(sessionID)
	if err == nil {
		t.Errorf("expected error getting results for completed/cleaned up session")
	}
}

func TestApp_CatalogAndMappingAPIs(t *testing.T) {
	app, _, _ := setupTestApp(t)

	// Save Catalog
	cat, err := app.SaveCatalog(CatalogDTO{
		Name:     "API Cat",
		SyncMode: "mirror",
	})
	if err != nil {
		t.Fatalf("SaveCatalog failed: %v", err)
	}

	// List Catalogs
	cats, err := app.ListCatalogs()
	if err != nil || len(cats) != 1 {
		t.Fatalf("ListCatalogs failed")
	}

	// Save Mapping
	m, err := app.SaveMapping(MappingDTO{
		CatalogID:  cat.ID,
		Name:       "API Map",
		SourceType: "local",
	})
	if err != nil {
		t.Fatalf("SaveMapping failed: %v", err)
	}

	// Get Mappings
	maps, err := app.GetMappings(cat.ID)
	if err != nil || len(maps) != 1 {
		t.Fatalf("GetMappings failed")
	}

	// Delete Mapping
	err = app.DeleteMapping(m.ID)
	if err != nil {
		t.Fatalf("DeleteMapping failed: %v", err)
	}

	// Delete Catalog
	err = app.DeleteCatalog(cat.ID)
	if err != nil {
		t.Fatalf("DeleteCatalog failed: %v", err)
	}
}

func TestApp_SettingsAPI(t *testing.T) {
	app, _, _ := setupTestApp(t)

	err := app.SetSetting("theme", "light")
	if err != nil {
		t.Fatalf("SetSetting failed: %v", err)
	}

	val, err := app.GetSetting("theme")
	if err != nil || val != "light" {
		t.Fatalf("GetSetting failed")
	}
}

func TestApp_CancelSync(t *testing.T) {
	app, _, _ := setupTestApp(t)
	
	// Simply ensure it doesn't panic when no sync is running
	app.CancelSync()
}
