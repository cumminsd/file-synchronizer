package storage_test

import (
	"testing"
	"synchronizer/internal/adapter/storage"
)

func TestStorageFactory(t *testing.T) {
	factory := storage.NewDefaultStorageFactory()
	
	adapter, err := factory.CreateAdapter("local", "/tmp", nil)
	if err != nil {
		t.Fatalf("expected to create local adapter, got error: %v", err)
	}
	if adapter == nil {
		t.Fatalf("expected adapter, got nil")
	}

	_, err = factory.CreateAdapter("unknown", "/tmp", nil)
	if err == nil {
		t.Fatalf("expected error for unknown adapter, got nil")
	}
}
