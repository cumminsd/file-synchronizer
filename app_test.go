package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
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
	app := NewApp(statePort, logPort, syncEngine, storageFactory, nil, "0.1.0-test", "")
	app.isTest = true
	_ = app.ServiceStartup(context.Background(), application.ServiceOptions{})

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
	if err := os.WriteFile(filepath.Join(sourcePath, "test.txt"), []byte("hello"), 0644); err != nil { //nolint:errcheck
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
		IsActive:           true,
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
	summary, err := app.Sync(sessionID, true, nil) //nolint:errcheck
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

func TestApp_TwoWaySyncAndConflict(t *testing.T) {
	app, statePort, _ := setupTestApp(t)

	catID, _ := statePort.CreateCatalog(port.Catalog{Name: "Test Two-Way", SyncMode: "two_way"})
	sourcePath := t.TempDir()
	destPath := t.TempDir()

	_, _ = statePort.CreateMapping(port.Mapping{
		CatalogID:          catID,
		SourceType:         "local",
		SourcePath:         sourcePath,
		DestinationType:    "local",
		DestinationPath:    destPath,
		ComparisonStrategy: "size_and_date",
		IsActive:           true,
	})

	// Create file in source and sync it
	os.WriteFile(filepath.Join(sourcePath, "test.txt"), []byte("v1"), 0644) //nolint:errcheck
	
	sessionID, _ := app.RunScan(catID)
	app.Sync(sessionID, false, nil) //nolint:errcheck

	// Modify file in BOTH source and dest to trigger a conflict.
	// Use different sizes so size_and_date mode detects the difference.
	os.WriteFile(filepath.Join(sourcePath, "test.txt"), []byte("v2-src"), 0644) //nolint:errcheck
	os.WriteFile(filepath.Join(destPath, "test.txt"), []byte("v2-dst-longer"), 0644) //nolint:errcheck

	// Run Scan again
	sessionID, _ = app.RunScan(catID)
	results, _ := app.GetScanResults(sessionID)

	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if results[0].Status != "conflict" {
		t.Errorf("expected conflict status, got %s", results[0].Status)
	}
	if results[0].ProposedAction != "conflict" {
		t.Errorf("expected conflict action, got %s", results[0].ProposedAction)
	}
	
	// Choose to copy to dest (resolve conflict)
	items, _ := statePort.GetPreviewItems(sessionID, 0, 10)
	items[0].ChosenAction = "copy_to_dest"
	statePort.SavePreviewItems(items) //nolint:errcheck
	
	// Execute the sync
	summary, err := app.Sync(sessionID, false, nil) //nolint:errcheck
	if err != nil {
		t.Fatalf("Sync failed: %v", err)
	}
	if summary.FilesCopied != 1 {
		t.Errorf("expected 1 file copied, got %d", summary.FilesCopied)
	}
	
	// Verify dest has the resolved content
	b, _ := os.ReadFile(filepath.Join(destPath, "test.txt"))
	if string(b) != "v2-src" {
		t.Errorf("expected dest to be resolved to 'v2-src', got %s", string(b))
	}
}

func TestApp_CheckForUpdate_DevVersion(t *testing.T) {
	app, _, _ := setupTestApp(t)
	app.version = "0.4.2-dev"

	info, err := app.CheckForUpdate()
	if err != nil {
		t.Fatalf("CheckForUpdate returned unexpected error for dev version: %v", err)
	}
	if info.Available {
		t.Fatalf("CheckForUpdate returned Available=true for dev version, want false")
	}
}
