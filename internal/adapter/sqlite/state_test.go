package sqlite_test

import (
	"testing"
	"time"

	"synchronizer/internal/adapter/sqlite"
	"synchronizer/internal/port"
)

func setupTestDB(t *testing.T) (*sqlite.StateAdapter, func()) {
	// Use an in-memory database for fast, isolated tests
	db, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatalf("failed to open in-memory db: %v", err)
	}

	if err := sqlite.Migrate(db); err != nil {
		t.Fatalf("failed to migrate in-memory db: %v", err)
	}

	adapter := sqlite.NewStateAdapter(db)
	return adapter, func() { db.Close() }
}

func TestStateAdapter_CatalogLifecycle(t *testing.T) {
	adapter, cleanup := setupTestDB(t)
	defer cleanup()

	// 1. Create Catalog
	c := port.Catalog{
		Name:            "Test Catalog",
		Description:     "Test Description",
		SyncMode:        "two_way",
		CaseSensitivity: "sensitive",
	}

	id, err := adapter.CreateCatalog(c)
	if err != nil {
		t.Fatalf("CreateCatalog failed: %v", err)
	}
	if id == 0 {
		t.Fatalf("expected non-zero id, got 0")
	}

	// 2. Get Catalog
	fetched, err := adapter.GetCatalog(id)
	if err != nil {
		t.Fatalf("GetCatalog failed: %v", err)
	}
	if fetched == nil {
		t.Fatalf("expected catalog, got nil")
	}
	if fetched.Name != c.Name {
		t.Errorf("expected name %q, got %q", c.Name, fetched.Name)
	}

	// 3. Update Catalog
	fetched.Description = "Updated Description"
	err = adapter.UpdateCatalog(*fetched)
	if err != nil {
		t.Fatalf("UpdateCatalog failed: %v", err)
	}

	updated, err := adapter.GetCatalog(id)
	if err != nil {
		t.Fatalf("GetCatalog failed: %v", err)
	}
	if updated.Description != "Updated Description" {
		t.Errorf("expected updated description, got %q", updated.Description)
	}
	if updated.UpdatedAt.Before(fetched.UpdatedAt) {
		t.Errorf("expected updated_at to increase")
	}
}

func TestStateAdapter_FileState(t *testing.T) {
	adapter, cleanup := setupTestDB(t)
	defer cleanup()

	// Setup fake catalog and mapping for foreign key constraints
	catID, _ := adapter.CreateCatalog(port.Catalog{Name: "Cat", SyncMode: "two_way", CaseSensitivity: "sensitive"})
	mapID, _ := adapter.CreateMapping(port.Mapping{
		CatalogID:          catID,
		SourceType:         "local",
		SourcePath:         "/a",
		DestinationType:    "local",
		DestinationPath:    "/b",
		ComparisonStrategy: "size_and_date",
	})

	// 1. Save File State
	now := time.Now().UTC().Truncate(time.Second) // Truncate because sqlite stores as strings
	state := port.FileState{
		MappingID:    mapID,
		Side:         "source",
		RelativePath: "test.txt",
		SizeBytes:    100,
		LastModified: now,
		SyncedAt:     now,
	}

	err := adapter.SaveFileState(state)
	if err != nil {
		t.Fatalf("SaveFileState failed: %v", err)
	}

	// 2. Get File State
	fetched, err := adapter.GetFileState(mapID, "source", "test.txt")
	if err != nil {
		t.Fatalf("GetFileState failed: %v", err)
	}
	if fetched == nil {
		t.Fatalf("expected file state, got nil")
	}
	if fetched.SizeBytes != 100 {
		t.Errorf("expected size 100, got %d", fetched.SizeBytes)
	}
	
	// 3. Upsert File State (Update existing)
	state.SizeBytes = 200
	err = adapter.SaveFileState(state)
	if err != nil {
		t.Fatalf("SaveFileState (upsert) failed: %v", err)
	}
	
	fetched, _ = adapter.GetFileState(mapID, "source", "test.txt")
	if fetched.SizeBytes != 200 {
		t.Errorf("expected size 200 after upsert, got %d", fetched.SizeBytes)
	}
}
