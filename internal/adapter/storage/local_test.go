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
		os.MkdirAll(filepath.Dir(path), 0755)
		os.WriteFile(path, []byte("hello"), 0644)
	}

	adapter := storage.NewLocalDiskAdapter()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	// 2. Walk the directory
	entriesCh, errsCh := adapter.Walk(ctx, dir, nil)
	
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
	adapter := storage.NewLocalDiskAdapter()
	ctx := context.Background()
	path := filepath.Join(dir, "test.txt")
	
	// Write
	w, err := adapter.OpenWriter(ctx, path)
	if err != nil {
		t.Fatalf("OpenWriter failed: %v", err)
	}
	w.Write([]byte("data"))
	w.Close()
	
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
	r.Close()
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
