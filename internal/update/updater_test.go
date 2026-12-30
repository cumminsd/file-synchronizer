package update

import (
	"context"
	"testing"
)

func TestIsDevVersion(t *testing.T) {
	tests := []struct {
		version string
		want    bool
	}{
		{version: "0.1.0-dev", want: true},
		{version: "0.4.2-dev", want: true},
		{version: "1.0.0-DEV", want: true},
		{version: "dev", want: true},
		{version: "", want: true},
		{version: "  ", want: true},
		{version: "0.4.1", want: false},
		{version: "1.2.3", want: false},
		{version: "v1.2.3", want: false},
	}

	for _, tc := range tests {
		if got := IsDevVersion(tc.version); got != tc.want {
			t.Errorf("IsDevVersion(%q) = %v, want %v", tc.version, got, tc.want)
		}
	}
}

func TestUpdater_CheckForUpdate_DevVersionNeverAvailable(t *testing.T) {
	// Zero-value Updater has a nil inner selfupdate.Updater; if CheckForUpdate
	// attempted a network call, it would panic. Dev versions must short-circuit.
	u := &Updater{}

	for _, v := range []string{"0.1.0-dev", "0.4.2-dev", "dev", ""} {
		rel, available, err := u.CheckForUpdate(context.Background(), v)
		if err != nil {
			t.Fatalf("CheckForUpdate(%q) unexpected error: %v", v, err)
		}
		if available {
			t.Fatalf("CheckForUpdate(%q) available = true, want false", v)
		}
		if rel != nil {
			t.Fatalf("CheckForUpdate(%q) release = %v, want nil", v, rel)
		}
	}
}
