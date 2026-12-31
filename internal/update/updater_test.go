package update

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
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

func TestUpdater_CheckForUpdate(t *testing.T) {
	payload := map[string]any{
		"tag_name":   "v0.4.6",
		"html_url":   "https://github.com/cumminsd/file-synchronizer/releases/tag/v0.4.6",
		"body":       "Bug fixes",
		"draft":      false,
		"prerelease": false,
		"assets": []map[string]string{
			{"name": "synchronizer-setup-0.4.6-amd64.exe", "browser_download_url": "https://example.com/setup.exe"},
			{"name": "SHA256SUMS.txt", "browser_download_url": "https://example.com/SHA256SUMS.txt"},
		},
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payload)
	}))
	defer srv.Close()

	u := newTestUpdater(srv.URL, srv.Client(), "windows", "amd64")

	t.Run("newer version available", func(t *testing.T) {
		rel, available, err := u.CheckForUpdate(context.Background(), "0.4.5")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !available {
			t.Fatal("expected available = true")
		}
		if rel.Version != "0.4.6" {
			t.Fatalf("got version %q, want 0.4.6", rel.Version)
		}
		if len(rel.Assets) != 2 {
			t.Fatalf("got %d assets, want 2", len(rel.Assets))
		}
	})

	t.Run("same version not available", func(t *testing.T) {
		_, available, err := u.CheckForUpdate(context.Background(), "0.4.6")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if available {
			t.Fatal("expected available = false")
		}
	})

	t.Run("newer local version not available", func(t *testing.T) {
		_, available, err := u.CheckForUpdate(context.Background(), "0.5.0")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if available {
			t.Fatal("expected available = false")
		}
	})
}

func TestUpdater_CheckForUpdate_SkipsPrerelease(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"tag_name":   "v0.5.0-rc1",
			"prerelease": true,
		})
	}))
	defer srv.Close()

	u := newTestUpdater(srv.URL, srv.Client(), "windows", "amd64")
	_, available, err := u.CheckForUpdate(context.Background(), "0.4.5")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if available {
		t.Fatal("expected prerelease to be skipped")
	}
}

func TestUpdater_SelectInstallerAsset(t *testing.T) {
	rel := &Release{
		Version: "0.4.6",
		Assets: []Asset{
			{Name: "synchronizer-setup-0.4.6-amd64.exe", DownloadURL: "https://example.com/win"},
			{Name: "synchronizer-windows-amd64-portable.zip", DownloadURL: "https://example.com/win-zip"},
			{Name: "synchronizer-macos-arm64.dmg", DownloadURL: "https://example.com/mac"},
			{Name: "synchronizer-linux-amd64.tar.gz", DownloadURL: "https://example.com/linux"},
		},
	}

	if a, ok := (&Updater{goos: "windows", goarch: "amd64"}).SelectInstallerAsset(rel); !ok || a.Name != "synchronizer-setup-0.4.6-amd64.exe" {
		t.Fatalf("windows got (%+v, %v), want setup exe", a, ok)
	}
	if a, ok := (&Updater{goos: "darwin", goarch: "arm64"}).SelectInstallerAsset(rel); !ok || a.Name != "synchronizer-macos-arm64.dmg" {
		t.Fatalf("darwin got (%+v, %v), want dmg", a, ok)
	}
	if _, ok := (&Updater{goos: "linux", goarch: "amd64"}).SelectInstallerAsset(rel); ok {
		t.Fatal("linux should fall back to release page URL")
	}
}

func TestUpdater_PerformUpdate_WindowsInstallerAndChecksum(t *testing.T) {
	installerBytes := []byte("fake-nsis-installer-binary")
	sum := sha256.Sum256(installerBytes)
	validSums := hex.EncodeToString(sum[:]) + "  synchronizer-setup-0.4.6-amd64.exe\n"

	var serveSums string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/SHA256SUMS.txt":
			_, _ = w.Write([]byte(serveSums))
		case "/synchronizer-setup-0.4.6-amd64.exe":
			_, _ = w.Write(installerBytes)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	rel := &Release{
		Version: "0.4.6",
		URL:     "https://github.com/cumminsd/file-synchronizer/releases/tag/v0.4.6",
		Assets: []Asset{
			{Name: "SHA256SUMS.txt", DownloadURL: srv.URL + "/SHA256SUMS.txt"},
			{Name: "synchronizer-setup-0.4.6-amd64.exe", DownloadURL: srv.URL + "/synchronizer-setup-0.4.6-amd64.exe"},
		},
	}

	t.Run("valid checksum downloads and launches installer", func(t *testing.T) {
		serveSums = validSums
		var launchedPath string
		u := newTestUpdater(srv.URL, srv.Client(), "windows", "amd64")
		u.launchFile = func(path string) error {
			launchedPath = path
			return nil
		}

		shouldQuit, err := u.PerformUpdate(context.Background(), rel)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !shouldQuit {
			t.Fatal("expected shouldQuit = true on Windows")
		}
		if !strings.HasSuffix(launchedPath, "synchronizer-setup-0.4.6-amd64.exe") {
			t.Fatalf("launched unexpected path: %q", launchedPath)
		}
		_ = os.Remove(launchedPath)
	})

	t.Run("checksum mismatch aborts without launching", func(t *testing.T) {
		serveSums = strings.Repeat("0", 64) + "  synchronizer-setup-0.4.6-amd64.exe\n"
		launched := false
		u := newTestUpdater(srv.URL, srv.Client(), "windows", "amd64")
		u.launchFile = func(path string) error {
			launched = true
			return nil
		}

		_, err := u.PerformUpdate(context.Background(), rel)
		if err == nil {
			t.Fatal("expected checksum mismatch error")
		}
		if launched {
			t.Fatal("installer must not be launched on checksum mismatch")
		}
	})
}

func TestUpdater_PerformUpdate_LinuxReplacesBinary(t *testing.T) {
	newBin := []byte("new-linux-binary-content")
	var tarBuf bytes.Buffer
	gw := gzip.NewWriter(&tarBuf)
	tw := tar.NewWriter(gw)
	if err := tw.WriteHeader(&tar.Header{
		Name: "synchronizer-linux-amd64",
		Mode: 0755,
		Size: int64(len(newBin)),
	}); err != nil {
		t.Fatalf("WriteHeader failed: %v", err)
	}
	if _, err := tw.Write(newBin); err != nil {
		t.Fatalf("Write failed: %v", err)
	}
	_ = tw.Close()
	_ = gw.Close()

	tarBytes := tarBuf.Bytes()
	sum := sha256.Sum256(tarBytes)
	validSums := hex.EncodeToString(sum[:]) + "  synchronizer-linux-amd64.tar.gz\n"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/SHA256SUMS.txt":
			_, _ = w.Write([]byte(validSums))
		case "/synchronizer-linux-amd64.tar.gz":
			_, _ = w.Write(tarBytes)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	targetExe := filepath.Join(t.TempDir(), "synchronizer")
	if err := os.WriteFile(targetExe, []byte("old-binary"), 0755); err != nil {
		t.Fatalf("failed to seed targetExe: %v", err)
	}

	u := newTestUpdater(srv.URL, srv.Client(), "linux", "amd64")
	u.executablePath = func() (string, error) { return targetExe, nil }

	rel := &Release{
		Version: "0.4.6",
		URL:     "https://github.com/cumminsd/file-synchronizer/releases/tag/v0.4.6",
		Assets: []Asset{
			{Name: "SHA256SUMS.txt", DownloadURL: srv.URL + "/SHA256SUMS.txt"},
			{Name: "synchronizer-linux-amd64.tar.gz", DownloadURL: srv.URL + "/synchronizer-linux-amd64.tar.gz"},
		},
	}

	shouldQuit, err := u.PerformUpdate(context.Background(), rel)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if shouldQuit {
		t.Fatal("expected shouldQuit = false on Linux")
	}

	got, err := os.ReadFile(targetExe)
	if err != nil {
		t.Fatalf("failed to read updated binary: %v", err)
	}
	if string(got) != string(newBin) {
		t.Fatalf("updated binary = %q, want %q", got, newBin)
	}
}

func TestUpdater_OpenReleasePage(t *testing.T) {
	var openedURL string
	u := newTestUpdater("https://example.com", http.DefaultClient, "linux", "amd64")
	u.openURL = func(url string) error {
		openedURL = url
		return nil
	}

	rel := &Release{
		Version: "0.4.6",
		URL:     "https://github.com/cumminsd/file-synchronizer/releases/tag/v0.4.6",
	}

	if err := u.OpenReleasePage(rel); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if openedURL != rel.URL {
		t.Fatalf("openedURL = %q, want %q", openedURL, rel.URL)
	}
}
