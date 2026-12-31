package update

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/Masterminds/semver/v3"
)

const (
	latestReleaseAPIURL = "https://api.github.com/repos/cumminsd/file-synchronizer/releases/latest"
	checksumAssetName   = "SHA256SUMS.txt"
)

// Release describes a published GitHub release and its downloadable assets.
type Release struct {
	TagName string
	Version string
	URL     string
	Notes   string
	Assets  []Asset
}

// Asset represents a single file attached to a GitHub release.
type Asset struct {
	Name        string
	DownloadURL string
}

// IsDevVersion reports whether version represents a development build rather than a release.
func IsDevVersion(version string) bool {
	v := strings.TrimSpace(strings.ToLower(version))
	return v == "" || v == "dev" || strings.HasSuffix(v, "-dev")
}

// Updater checks GitHub Releases for newer versions and launches platform installers.
type Updater struct {
	apiURL         string
	httpClient     *http.Client
	goos           string
	goarch         string
	launchFile     func(path string) error
	openURL        func(url string) error
	executablePath func() (string, error)
}

// NewUpdater creates an Updater configured for the current platform.
func NewUpdater() (*Updater, error) {
	return &Updater{
		apiURL:         latestReleaseAPIURL,
		httpClient:     &http.Client{Timeout: 60 * time.Second},
		goos:           runtime.GOOS,
		goarch:         runtime.GOARCH,
		launchFile:     defaultLaunchFile,
		openURL:        defaultOpenURL,
		executablePath: defaultExecutablePath,
	}, nil
}

// Platform returns the target OS name (e.g., "windows", "darwin", "linux").
func (u *Updater) Platform() string {
	if u.goos != "" {
		return u.goos
	}
	return runtime.GOOS
}

func newTestUpdater(apiURL string, client *http.Client, goos, goarch string) *Updater {
	return &Updater{
		apiURL:         apiURL,
		httpClient:     client,
		goos:           goos,
		goarch:         goarch,
		launchFile:     func(string) error { return nil },
		openURL:        func(string) error { return nil },
		executablePath: defaultExecutablePath,
	}
}

type githubReleaseResponse struct {
	TagName    string `json:"tag_name"`
	HTMLURL    string `json:"html_url"`
	Body       string `json:"body"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
	Assets     []struct {
		Name               string `json:"name"`
		BrowserDownloadURL string `json:"browser_download_url"`
	} `json:"assets"`
}

// CheckForUpdate queries GitHub Releases and reports whether a newer stable release exists.
func (u *Updater) CheckForUpdate(ctx context.Context, currentVersion string) (*Release, bool, error) {
	if IsDevVersion(currentVersion) {
		return nil, false, nil
	}
	if u.httpClient == nil || u.apiURL == "" {
		return nil, false, fmt.Errorf("updater not initialized")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.apiURL, nil)
	if err != nil {
		return nil, false, fmt.Errorf("failed to build update request: %w", err)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "file-synchronizer")

	resp, err := u.httpClient.Do(req)
	if err != nil {
		return nil, false, fmt.Errorf("failed to check for updates: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck

	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("failed to check for updates: unexpected status %s", resp.Status)
	}

	var gh githubReleaseResponse
	if err := json.NewDecoder(resp.Body).Decode(&gh); err != nil {
		return nil, false, fmt.Errorf("failed to parse update response: %w", err)
	}
	if gh.Draft || gh.Prerelease || gh.TagName == "" {
		return nil, false, nil
	}

	latestVer, err := semver.NewVersion(gh.TagName)
	if err != nil {
		return nil, false, fmt.Errorf("invalid release version %q: %w", gh.TagName, err)
	}
	currentVer, err := semver.NewVersion(strings.TrimSpace(currentVersion))
	if err != nil {
		return nil, false, fmt.Errorf("invalid current version %q: %w", currentVersion, err)
	}

	if !latestVer.GreaterThan(currentVer) {
		return nil, false, nil
	}

	assets := make([]Asset, 0, len(gh.Assets))
	for _, a := range gh.Assets {
		assets = append(assets, Asset{
			Name:        a.Name,
			DownloadURL: a.BrowserDownloadURL,
		})
	}

	return &Release{
		TagName: gh.TagName,
		Version: latestVer.String(),
		URL:     gh.HTMLURL,
		Notes:   gh.Body,
		Assets:  assets,
	}, true, nil
}

// SelectInstallerAsset returns the native installer asset for the current OS/arch, if one exists.
func (u *Updater) SelectInstallerAsset(rel *Release) (Asset, bool) {
	if rel == nil {
		return Asset{}, false
	}
	switch u.goos {
	case "windows":
		for _, a := range rel.Assets {
			lower := strings.ToLower(a.Name)
			if strings.HasPrefix(lower, "synchronizer-setup-") && strings.HasSuffix(lower, "-"+u.goarch+".exe") {
				return a, true
			}
		}
	case "darwin":
		for _, a := range rel.Assets {
			lower := strings.ToLower(a.Name)
			if strings.HasSuffix(lower, "-"+u.goarch+".dmg") {
				return a, true
			}
		}
	}
	return Asset{}, false
}

// OpenReleasePage opens the GitHub release page in the user's default browser.
func (u *Updater) OpenReleasePage(release *Release) error {
	if release == nil || release.URL == "" {
		return fmt.Errorf("no release URL available")
	}
	if err := u.openURL(release.URL); err != nil {
		return fmt.Errorf("failed to open release page: %w", err)
	}
	return nil
}

// PerformUpdate downloads and applies the update for the current platform:
// - Windows/macOS: downloads and verifies the native installer (.exe / .dmg) and launches it.
// - Linux: downloads and verifies the .tar.gz archive and replaces the running binary in-place.
// It returns shouldQuit=true when the caller should exit so the installer can replace files in use.
func (u *Updater) PerformUpdate(ctx context.Context, release *Release) (bool, error) {
	if release == nil {
		return false, fmt.Errorf("no release provided")
	}

	if u.goos == "linux" {
		return false, u.performLinuxBinaryUpdate(ctx, release)
	}

	asset, ok := u.SelectInstallerAsset(release)
	if !ok {
		return false, u.OpenReleasePage(release)
	}

	expectedHash, err := u.fetchExpectedChecksum(ctx, release, asset.Name)
	if err != nil {
		return false, err
	}

	destPath := filepath.Join(os.TempDir(), filepath.Base(asset.Name))
	if err := u.downloadAndVerify(ctx, asset.DownloadURL, destPath, expectedHash); err != nil {
		return false, err
	}

	if err := u.launchFile(destPath); err != nil {
		return false, fmt.Errorf("failed to launch installer: %w", err)
	}

	// Windows locks running .exe files, so the app should exit while the installer runs.
	return u.goos == "windows", nil
}

func (u *Updater) performLinuxBinaryUpdate(ctx context.Context, release *Release) error {
	var tarAsset Asset
	var found bool
	expectedSuffix := "-" + u.goarch + ".tar.gz"
	for _, a := range release.Assets {
		lower := strings.ToLower(a.Name)
		if strings.Contains(lower, "linux") && strings.HasSuffix(lower, expectedSuffix) {
			tarAsset = a
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("linux binary archive not found in release %s", release.TagName)
	}

	expectedHash, err := u.fetchExpectedChecksum(ctx, release, tarAsset.Name)
	if err != nil {
		return err
	}

	archivePath := filepath.Join(os.TempDir(), filepath.Base(tarAsset.Name))
	if err := u.downloadAndVerify(ctx, tarAsset.DownloadURL, archivePath, expectedHash); err != nil {
		return err
	}
	defer func() { _ = os.Remove(archivePath) }()

	exePath, err := u.executablePath()
	if err != nil {
		return fmt.Errorf("could not locate current executable: %w", err)
	}

	return replaceBinaryFromTarGz(archivePath, exePath, u.goarch)
}

func replaceBinaryFromTarGz(archivePath, exePath, goarch string) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return fmt.Errorf("failed to open archive: %w", err)
	}
	defer f.Close() //nolint:errcheck

	gz, err := gzip.NewReader(f)
	if err != nil {
		return fmt.Errorf("failed to decompress archive: %w", err)
	}
	defer gz.Close() //nolint:errcheck

	tr := tar.NewReader(gz)
	expectedBin := "synchronizer-linux-" + goarch
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("failed to read archive: %w", err)
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		base := filepath.Base(hdr.Name)
		if base != expectedBin && base != "synchronizer" {
			continue
		}

		tmpPath := exePath + ".new"
		out, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
		if err != nil {
			if os.IsPermission(err) {
				return fmt.Errorf("permission denied replacing %s; use Re-install to download the package instead", exePath)
			}
			return fmt.Errorf("failed to stage new binary: %w", err)
		}

		_, copyErr := io.Copy(out, tr)
		closeErr := out.Close()
		if copyErr != nil {
			_ = os.Remove(tmpPath)
			return fmt.Errorf("failed to extract new binary: %w", copyErr)
		}
		if closeErr != nil {
			_ = os.Remove(tmpPath)
			return fmt.Errorf("failed to close staged binary: %w", closeErr)
		}

		if err := os.Rename(tmpPath, exePath); err != nil {
			_ = os.Remove(tmpPath)
			if os.IsPermission(err) {
				return fmt.Errorf("permission denied replacing %s; use Re-install to download the package instead", exePath)
			}
			return fmt.Errorf("failed to replace binary: %w", err)
		}
		return nil
	}

	return fmt.Errorf("binary %q not found in archive", expectedBin)
}

func (u *Updater) fetchExpectedChecksum(ctx context.Context, release *Release, targetName string) (string, error) {
	var sumsAsset Asset
	var found bool
	for _, a := range release.Assets {
		if a.Name == checksumAssetName {
			sumsAsset = a
			found = true
			break
		}
	}
	if !found {
		return "", fmt.Errorf("release %s is missing %s", release.TagName, checksumAssetName)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, sumsAsset.DownloadURL, nil)
	if err != nil {
		return "", fmt.Errorf("failed to request %s: %w", checksumAssetName, err)
	}
	resp, err := u.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to download %s: %w", checksumAssetName, err)
	}
	defer resp.Body.Close() //nolint:errcheck

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to download %s: status %s", checksumAssetName, resp.Status)
	}

	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) >= 2 && filepath.Base(fields[1]) == targetName {
			return strings.ToLower(fields[0]), nil
		}
	}
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("failed to read %s: %w", checksumAssetName, err)
	}

	return "", fmt.Errorf("checksum for %s not found in %s", targetName, checksumAssetName)
}

func (u *Updater) downloadAndVerify(ctx context.Context, url, destPath, expectedHash string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("failed to create download request: %w", err)
	}
	resp, err := u.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to download installer: %w", err)
	}
	defer resp.Body.Close() //nolint:errcheck

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("failed to download installer: status %s", resp.Status)
	}

	f, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
	if err != nil {
		return fmt.Errorf("failed to create installer file: %w", err)
	}

	hasher := sha256.New()
	_, copyErr := io.Copy(io.MultiWriter(f, hasher), resp.Body)
	closeErr := f.Close()
	if copyErr != nil {
		_ = os.Remove(destPath)
		return fmt.Errorf("failed to write installer: %w", copyErr)
	}
	if closeErr != nil {
		_ = os.Remove(destPath)
		return fmt.Errorf("failed to close installer: %w", closeErr)
	}

	actualHash := hex.EncodeToString(hasher.Sum(nil))
	if actualHash != expectedHash {
		_ = os.Remove(destPath)
		return fmt.Errorf("installer checksum mismatch: expected %s, got %s", expectedHash, actualHash)
	}

	return nil
}

func defaultExecutablePath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		return resolved, nil
	}
	return exe, nil
}

func defaultLaunchFile(path string) error {
	switch runtime.GOOS {
	case "windows":
		return exec.Command(path).Start()
	case "darwin":
		return exec.Command("open", path).Start()
	default:
		return exec.Command("xdg-open", path).Start()
	}
}

func defaultOpenURL(url string) error {
	switch runtime.GOOS {
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		return exec.Command("open", url).Start()
	default:
		return exec.Command("xdg-open", url).Start()
	}
}
