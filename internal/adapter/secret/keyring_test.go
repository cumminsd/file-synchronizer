package secret_test

import (
	"testing"

	"github.com/zalando/go-keyring"
	"synchronizer/internal/adapter/secret"
)

func TestKeyringStore(t *testing.T) {
	// Enable memory mock for keyring during tests so it works in CI/headless environments
	keyring.MockInit()

	store := secret.NewKeyringStore()
	ref := "test-secret-ref"
	secretValue := "super-secret-password-123"

	// 1. Store
	if err := store.Store(ref, secretValue); err != nil {
		t.Fatalf("Store failed: %v", err)
	}

	// 2. Fetch
	fetched, err := store.Fetch(ref)
	if err != nil {
		t.Fatalf("Fetch failed: %v", err)
	}
	if fetched != secretValue {
		t.Errorf("expected %q, got %q", secretValue, fetched)
	}

	// 3. Delete
	if err := store.Delete(ref); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	// 4. Fetch after delete should fail
	_, err = store.Fetch(ref)
	if err == nil {
		t.Errorf("expected Fetch to fail after Delete")
	}
}
