package update

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/creativeprojects/go-selfupdate"
)

const (
	repoName = "cumminsd/file-synchronizer"
)

// IsDevVersion reports whether version represents a development build rather than a release.
func IsDevVersion(version string) bool {
	v := strings.TrimSpace(strings.ToLower(version))
	return v == "" || v == "dev" || strings.HasSuffix(v, "-dev")
}

// Updater handles checking for and applying application updates.
type Updater struct {
	updater *selfupdate.Updater
}

// NewUpdater creates a new instance of Updater.
func NewUpdater() (*Updater, error) {
	// TEMPORARY: Hardcode the token here for private repo access.
	// We use os.Setenv because go-selfupdate automatically looks for GITHUB_TOKEN.
	_ = os.Setenv("GITHUB_TOKEN", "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")

	// Let's create an updater instance for GitHub.
	up, err := selfupdate.NewUpdater(selfupdate.Config{
		Validator: &selfupdate.ChecksumValidator{UniqueFilename: "SHA256SUMS.txt"},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create updater: %w", err)
	}

	return &Updater{
		updater: up,
	}, nil
}

// CheckForUpdate checks if there is a newer release available on GitHub.
// It returns the release details and a boolean indicating if an update is available.
func (u *Updater) CheckForUpdate(ctx context.Context, currentVersion string) (*selfupdate.Release, bool, error) {
	if IsDevVersion(currentVersion) {
		return nil, false, nil
	}

	latest, found, err := u.updater.DetectLatest(ctx, selfupdate.ParseSlug(repoName))
	if err != nil {
		return nil, false, fmt.Errorf("failed to check for updates: %w", err)
	}

	if !found {
		return nil, false, nil
	}

	if latest.LessOrEqual(currentVersion) {
		return nil, false, nil
	}

	return latest, true, nil
}

// PerformUpdate downloads and applies the given release.
func (u *Updater) PerformUpdate(ctx context.Context, release *selfupdate.Release) error {
	exe, err := selfupdate.ExecutablePath()
	if err != nil {
		return fmt.Errorf("could not locate executable path: %w", err)
	}

	if err := u.updater.UpdateTo(ctx, release, exe); err != nil {
		return fmt.Errorf("failed to perform update: %w", err)
	}

	return nil
}
