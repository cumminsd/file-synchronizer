package storage_test

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"synchronizer/internal/adapter/storage"
)

func TestLocalDiskAdapter_Walk(t *testing.T) {
	// 1. Setup temporary directory
	dir := t.TempDir()
	
	// Create some files
	files := []string{
		"file1.txt",
		"folder/file2.txt",
		"folder/subfolder/file3.txt",
	}

	for _, f := range files {
		path := filepath.Join(dir, f)
		os.MkdirAll(filepath.Dir(path), 0755) //nolint:errcheck
		os.WriteFile(path, []byte("hello"), 0644) //nolint:errcheck
	}

	adapter := storage.NewLocalDiskAdapter(dir)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// 2. Walk the directory
	entriesCh, errsCh := adapter.Walk(ctx, nil)
	
	var foundFiles []string
	
	for {
		select {
		case err, ok := <-errsCh:
			if ok && err != nil {
				t.Fatalf("Walk encountered error: %v", err)
			}
			errsCh = nil
		case entry, ok := <-entriesCh:
			if !ok {
				entriesCh = nil
			} else {
				foundFiles = append(foundFiles, entry.RelativePath)
			}
		}
		
		if errsCh == nil && entriesCh == nil {
			break
		}
	}
	
	// 3. Verify
	if len(foundFiles) != 3 {
		t.Errorf("expected 3 files, got %d: %v", len(foundFiles), foundFiles)
	}
	
	// Check if paths are normalized to forward slash
	hasSubfolderFile := false
	for _, f := range foundFiles {
		if f == "folder/subfolder/file3.txt" {
			hasSubfolderFile = true
		}
	}
	if !hasSubfolderFile {
		t.Errorf("expected to find normalized path 'folder/subfolder/file3.txt', got: %v", foundFiles)
	}
}

func TestLocalDiskAdapter_ReadWriteDelete(t *testing.T) {
	dir := t.TempDir()
	adapter := storage.NewLocalDiskAdapter(dir)
	ctx := context.Background()
	path := "test.txt"
	
	// Write
	w, err := adapter.OpenWriter(ctx, path)
	if err != nil {
		t.Fatalf("OpenWriter failed: %v", err)
	}
	w.Write([]byte("data")) //nolint:errcheck
	w.Close() //nolint:errcheck
	
	// Stat
	stat, err := adapter.Stat(ctx, path)
	if err != nil {
		t.Fatalf("Stat failed: %v", err)
	}
	if stat.Size != 4 {
		t.Errorf("expected size 4, got %d", stat.Size)
	}
	
	// Read
	r, err := adapter.OpenReader(ctx, path)
	if err != nil {
		t.Fatalf("OpenReader failed: %v", err)
	}
	content, _ := io.ReadAll(r)
	r.Close() //nolint:errcheck
	if string(content) != "data" {
		t.Errorf("expected 'data', got %q", string(content))
	}
	
	// Delete
	err = adapter.DeleteFile(ctx, path)
	if err != nil {
		t.Fatalf("DeleteFile failed: %v", err)
	}
	
	// Verify Delete
	_, err = adapter.Stat(ctx, path)
	if err == nil {
		t.Errorf("expected Stat to fail after DeleteFile")
	}
}

func TestLocalDiskAdapter_CapabilitiesAndHash(t *testing.T) {
	dir := t.TempDir()
	adapter := storage.NewLocalDiskAdapter(dir)
	
	caps := adapter.Capabilities()
	if !caps.ModifiedTime || !caps.ContentHash || caps.HashAlgorithm != "sha256" {
		t.Errorf("Unexpected capabilities: %+v", caps)
	}

	ctx := context.Background()
	path := "test.txt"
	
	w, _ := adapter.OpenWriter(ctx, path)
	w.Write([]byte("hello hash")) //nolint:errcheck
	w.Close() //nolint:errcheck
	
	stat, err := adapter.Stat(ctx, path)
	if err != nil {
		t.Fatalf("Stat failed: %v", err)
	}
	if stat.Size == 0 {
		t.Errorf("Expected stat to work")
	}
}

func TestLocalDiskAdapter_Walk_ShouldDescend(t *testing.T) {
	dir := t.TempDir()
	adapter := storage.NewLocalDiskAdapter(dir)

	files := []string{
		"file1.txt",
		"node_modules/file2.txt",
		"src/file3.txt",
	}

	for _, f := range files {
		path := filepath.Join(dir, f)
		os.MkdirAll(filepath.Dir(path), 0755) //nolint:errcheck
		os.WriteFile(path, []byte("hello"), 0644) //nolint:errcheck
	}

	shouldDescend := func(relDir string) bool {
		return relDir != "node_modules"
	}

	ctx := context.Background()
	entriesCh, _ := adapter.Walk(ctx, shouldDescend)

	var foundFiles []string
	for entry := range entriesCh {
		foundFiles = append(foundFiles, entry.RelativePath)
	}

	if len(foundFiles) != 2 {
		t.Errorf("expected 2 files (ignoring node_modules), got %d: %v", len(foundFiles), foundFiles)
	}
	for _, f := range foundFiles {
		if f == "node_modules/file2.txt" {
			t.Errorf("node_modules was not skipped!")
		}
	}
}

