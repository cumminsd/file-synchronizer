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
	return adapter, func() { db.Close() } //nolint:errcheck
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

	id, err := adapter.CreateCatalog(c) //nolint:errcheck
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
	catID, _ := adapter.CreateCatalog(port.Catalog{Name: "Cat", SyncMode: "two_way", CaseSensitivity: "sensitive"}) //nolint:errcheck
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

	err := adapter.SaveFileState(state) //nolint:errcheck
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
	err = adapter.SaveFileState(state) //nolint:errcheck
	if err != nil {
		t.Fatalf("SaveFileState (upsert) failed: %v", err)
	}
	
	fetched, _ = adapter.GetFileState(mapID, "source", "test.txt")
	if fetched.SizeBytes != 200 {
		t.Errorf("expected size 200 after upsert, got %d", fetched.SizeBytes)
	}
}

func TestStateAdapter_ListAndDeleteCatalog(t *testing.T) {
	adapter, cleanup := setupTestDB(t)
	defer cleanup()

	id, _ := adapter.CreateCatalog(port.Catalog{Name: "Cat 1", SyncMode: "two_way", CaseSensitivity: "sensitive"}) //nolint:errcheck
	adapter.CreateCatalog(port.Catalog{Name: "Cat 2", SyncMode: "two_way", CaseSensitivity: "sensitive"}) //nolint:errcheck

	catalogs, err := adapter.ListCatalogs()
	if err != nil {
		t.Fatalf("ListCatalogs failed: %v", err)
	}
	if len(catalogs) != 2 {
		t.Fatalf("expected 2 catalogs, got %d", len(catalogs))
	}

	err = adapter.DeleteCatalog(id)
	if err != nil {
		t.Fatalf("DeleteCatalog failed: %v", err)
	}

	catalogs, _ = adapter.ListCatalogs()
	if len(catalogs) != 1 {
		t.Fatalf("expected 1 catalog after delete, got %d", len(catalogs))
	}
}

func TestStateAdapter_MappingLifecycle(t *testing.T) {
	adapter, cleanup := setupTestDB(t)
	defer cleanup()

	catID, _ := adapter.CreateCatalog(port.Catalog{Name: "Cat", SyncMode: "two_way", CaseSensitivity: "sensitive"}) //nolint:errcheck
	m := port.Mapping{
		CatalogID:          catID,
		Name:               "Map 1",
		SourceType:         "local",
		SourcePath:         "/src",
		DestinationType:    "local",
		DestinationPath:    "/dst",
		ComparisonStrategy: "size_and_date",
	}

	mapID, err := adapter.CreateMapping(m)
	if err != nil {
		t.Fatalf("CreateMapping failed: %v", err)
	}

	fetched, err := adapter.GetMapping(mapID)
	if err != nil || fetched.Name != "Map 1" {
		t.Fatalf("GetMapping failed or incorrect name")
	}

	fetched.Name = "Updated Map"
	err = adapter.UpdateMapping(*fetched)
	if err != nil {
		t.Fatalf("UpdateMapping failed: %v", err)
	}

	maps, err := adapter.GetMappingsForCatalog(catID)
	if err != nil || len(maps) != 1 || maps[0].Name != "Updated Map" {
		t.Fatalf("GetMappingsForCatalog failed or returned incorrect data")
	}

	err = adapter.DeleteMapping(mapID)
	if err != nil {
		t.Fatalf("DeleteMapping failed: %v", err)
	}
}

func TestStateAdapter_Filters(t *testing.T) {
	adapter, cleanup := setupTestDB(t)
	defer cleanup()

	catID, _ := adapter.CreateCatalog(port.Catalog{Name: "Cat", SyncMode: "two_way", CaseSensitivity: "sensitive"}) //nolint:errcheck
	
	rules := []port.FilterRule{
		{Mode: "exclude", Kind: "dir_anywhere", Pattern: "node_modules", SortOrder: 1},
	}
	
	err := adapter.SaveFiltersForCatalog(catID, rules)
	if err != nil {
		t.Fatalf("SaveFiltersForCatalog failed: %v", err)
	}
	
	fetched, err := adapter.GetFiltersForCatalog(catID)
	if err != nil || len(fetched) != 1 || fetched[0].Pattern != "node_modules" {
		t.Fatalf("GetFiltersForCatalog failed")
	}
	
	global, err := adapter.GetGlobalExcludes()
	if err != nil || len(global) > 0 { // Default starts empty usually
		t.Logf("GetGlobalExcludes returned %d items", len(global))
	}
}

func TestStateAdapter_PreviewItems(t *testing.T) {
	adapter, cleanup := setupTestDB(t)
	defer cleanup()

	catID, _ := adapter.CreateCatalog(port.Catalog{Name: "Cat", SyncMode: "two_way", CaseSensitivity: "sensitive"}) //nolint:errcheck
	mapID, _ := adapter.CreateMapping(port.Mapping{
		CatalogID:          catID,
		SourceType:         "local",
		SourcePath:         "/a",
		DestinationType:    "local",
		DestinationPath:    "/b",
		ComparisonStrategy: "size_and_date",
	})

	items := []port.PreviewItem{
		{PreviewID: "preview123", MappingID: mapID, RelativePath: "file.txt", Status: "new", ProposedAction: "copy_to_dest"},
	}

	err := adapter.SavePreviewItems(items)
	if err != nil {
		t.Fatalf("SavePreviewItems failed: %v", err)
	}

	fetched, err := adapter.GetPreviewItems("preview123", 0, 100)
	if err != nil || len(fetched) != 1 || fetched[0].RelativePath != "file.txt" {
		t.Fatalf("GetPreviewItems failed")
	}

	err = adapter.DeletePreview("preview123")
	if err != nil {
		t.Fatalf("DeletePreview failed: %v", err)
	}
}

func TestStateAdapter_Settings(t *testing.T) {
	adapter, cleanup := setupTestDB(t)
	defer cleanup()

	err := adapter.SetSetting("theme", "dark")
	if err != nil {
		t.Fatalf("SetSetting failed: %v", err)
	}

	val, err := adapter.GetSetting("theme")
	if err != nil || val != "dark" {
		t.Fatalf("GetSetting failed or returned incorrect value")
	}
}

func TestStateAdapter_MappingFiltersAndFileState(t *testing.T) {
	adapter, cleanup := setupTestDB(t)
	defer cleanup()

	catID, _ := adapter.CreateCatalog(port.Catalog{Name: "Cat", SyncMode: "two_way", CaseSensitivity: "sensitive"}) //nolint:errcheck
	mapID, _ := adapter.CreateMapping(port.Mapping{
		CatalogID:          catID,
		SourceType:         "local",
		SourcePath:         "/a",
		DestinationType:    "local",
		DestinationPath:    "/b",
		ComparisonStrategy: "size_and_date",
	})
	
	// Test Filters
	rules := []port.FilterRule{
		{Mode: "include", Kind: "glob", Pattern: "*.go", SortOrder: 1},
	}
	
	err := adapter.SaveFiltersForMapping(mapID, rules)
	if err != nil {
		t.Fatalf("SaveFiltersForMapping failed: %v", err)
	}
	
	fetchedFilters, err := adapter.GetFiltersForMapping(mapID)
	if err != nil || len(fetchedFilters) != 1 || fetchedFilters[0].Pattern != "*.go" {
		t.Fatalf("GetFiltersForMapping failed")
	}

	// Test DeleteFileState
	now := time.Now().UTC().Truncate(time.Second)
	adapter.SaveFileState(port.FileState{ //nolint:errcheck
		MappingID:    mapID,
		Side:         "dest",
		RelativePath: "remove_me.txt",
		SizeBytes:    50,
		LastModified: now,
		SyncedAt:     now,
	})

	err = adapter.DeleteFileState(mapID, "dest", "remove_me.txt")
	if err != nil {
		t.Fatalf("DeleteFileState failed: %v", err)
	}

	fetchedState, _ := adapter.GetFileState(mapID, "dest", "remove_me.txt")
	if fetchedState != nil {
		t.Fatalf("expected nil after DeleteFileState, got state")
	}
}
