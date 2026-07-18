//go:build perf
// +build perf

package engine_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"synchronizer/internal/adapter/sqlite"
	"synchronizer/internal/adapter/storage"
	"synchronizer/internal/engine"
	"synchronizer/internal/port"
)

// generateTestTree generates numFiles empty files in a temp directory with a nested folder structure.
func generateTestTree(t testing.TB, numFiles int) string {
	dir := t.TempDir()
	
	// Create 100 directories, spread files across them
	dirs := 100
	for i := 0; i < dirs; i++ {
		err := os.Mkdir(filepath.Join(dir, fmt.Sprintf("dir_%d", i)), 0755)
		if err != nil {
			t.Fatalf("failed to create dir: %v", err)
		}
	}

	for i := 0; i < numFiles; i++ {
		dirIdx := i % dirs
		path := filepath.Join(dir, fmt.Sprintf("dir_%d", dirIdx), fmt.Sprintf("file_%d.txt", i))
		f, err := os.Create(path)
		if err != nil {
			t.Fatalf("failed to create file: %v", err)
		}
		f.Close()
	}

	return dir
}

// BenchmarkSyncScan benchmarks the scan phase of a sync operation on a small set of files
func BenchmarkSyncScan(b *testing.B) {
	db, err := sqlite.Open(":memory:")
	if err != nil {
		b.Fatalf("failed to open memory db: %v", err)
	}
	defer db.Close()

	if err := sqlite.Migrate(db); err != nil {
		b.Fatalf("failed to apply migrations: %v", err)
	}

	stateAdapter := sqlite.NewStateAdapter(db)
	syncEngine := engine.NewSyncEngine(stateAdapter)

	// Create 1000 files to scan
	testDir := generateTestTree(b, 1000)

	catID, _ := stateAdapter.CreateCatalog(port.Catalog{Name: "Bench"})
	mapReq := port.Mapping{
		CatalogID:          catID,
		Name:               "BenchMap",
		SourceType:         "local",
		SourcePath:         testDir,
		DestinationType:    "local",
		DestinationPath:    b.TempDir(),
		ComparisonStrategy: "size_and_date",
		IsActive:           true,
	}
	stateAdapter.CreateMapping(mapReq)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ctx, cancel := context.WithCancel(context.Background())
		source := storage.NewLocalDiskAdapter(mapReq.SourcePath)
		dest := storage.NewLocalDiskAdapter(mapReq.DestinationPath)
		
		_, err := syncEngine.Scan(ctx, source, dest, mapReq, nil, "two_way", port.ScanOptions{})
		if err != nil {
			b.Fatalf("RunSync failed: %v", err)
		}
		cancel()
	}
}

// TestPerf_LargeFixture_Scan generates 10,000 files and ensures the memory footprint remains bounded
// during a sync engine scan.
func TestPerf_LargeFixture_Scan(t *testing.T) {
	db, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatalf("failed to open memory db: %v", err)
	}
	defer db.Close()

	if err := sqlite.Migrate(db); err != nil {
		t.Fatalf("failed to apply migrations: %v", err)
	}

	stateAdapter := sqlite.NewStateAdapter(db)
	syncEngine := engine.NewSyncEngine(stateAdapter)

	numFiles := 10000
	testDir := generateTestTree(t, numFiles)

	catID, _ := stateAdapter.CreateCatalog(port.Catalog{Name: "LargeFixture"})
	mapReq := port.Mapping{
		CatalogID:          catID,
		Name:               "LargeFixtureMap",
		SourceType:         "local",
		SourcePath:         testDir,
		DestinationType:    "local",
		DestinationPath:    t.TempDir(),
		ComparisonStrategy: "size_and_date",
		IsActive:           true,
	}
	stateAdapter.CreateMapping(mapReq)

	// Run GC to get a baseline
	runtime.GC()
	var mStart runtime.MemStats
	runtime.ReadMemStats(&mStart)

	start := time.Now()
	
	ctx := context.Background()
	source := storage.NewLocalDiskAdapter(mapReq.SourcePath)
	dest := storage.NewLocalDiskAdapter(mapReq.DestinationPath)
	
	_, err = syncEngine.Scan(ctx, source, dest, mapReq, nil, "two_way", port.ScanOptions{})
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}

	duration := time.Since(start)

	var mEnd runtime.MemStats
	runtime.ReadMemStats(&mEnd)

	allocDiffMB := float64(mEnd.Alloc-mStart.Alloc) / 1024 / 1024

	t.Logf("Scanned %d files in %v", numFiles, duration)
	t.Logf("Memory Alloc delta: %.2f MB", allocDiffMB)

	// In Go 10k files shouldn't take more than 50MB to just scan and diff.
	if allocDiffMB > 50.0 {
		t.Errorf("Memory grew by %.2f MB, which exceeds 50MB budget for 10k files", allocDiffMB)
	}
}
