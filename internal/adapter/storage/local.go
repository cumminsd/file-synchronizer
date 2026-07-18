package storage

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/text/unicode/norm"

	"synchronizer/internal/port"
)

type LocalDiskAdapter struct {
	basePath string
}

func NewLocalDiskAdapter(basePath string) *LocalDiskAdapter {
	return &LocalDiskAdapter{basePath: basePath}
}


// enforceScope ensures that the resulting absolute path is strictly within the basePath.
func (a *LocalDiskAdapter) enforceScope(relPath string) (string, error) {
	absPath := filepath.Clean(filepath.Join(a.basePath, relPath))
	cleanBase := filepath.Clean(a.basePath)
	
	if absPath == cleanBase {
		return absPath, nil
	}
	
	if !strings.HasPrefix(absPath, cleanBase+string(filepath.Separator)) {
		return "", fmt.Errorf("security error: path escapes base scope (path: %s, base: %s)", relPath, a.basePath)
	}
	
	return absPath, nil
}

func (a *LocalDiskAdapter) Capabilities() port.CompareCapabilities {
	return port.CompareCapabilities{
		ModifiedTime:  true,
		ContentHash:   true,
		HashAlgorithm: "sha256",
	}
}



func (a *LocalDiskAdapter) Walk(ctx context.Context, shouldDescend func(relDir string) bool) (<-chan port.Entry, <-chan error) {
	entries := make(chan port.Entry, 100)
	errs := make(chan error, 1)

	go func() {
		defer close(entries)
		defer close(errs)

		// Convert root to absolute path to ensure clean relative paths
		absRoot, err := filepath.Abs(a.basePath)
		if err != nil {
			errs <- fmt.Errorf("failed to get absolute path for root %s: %w", a.basePath, err)
			return
		}

		err = filepath.WalkDir(absRoot, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				// If we can't access a file/dir, we just skip it or log it.
				// Returning err will stop the entire walk. Let's return nil to continue,
				// but perhaps we should yield it as a skipped file error.
				return nil
			}

			// Skip symlinks
			if d.Type()&fs.ModeSymlink != 0 {
				return nil
			}

			// Check context cancellation
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
			}

			if path == absRoot {
				return nil
			}

			relPath, err := filepath.Rel(absRoot, path)
			if err != nil {
				return nil
			}
			
			// Normalize to forward slashes for internal consistency
			relPath = filepath.ToSlash(relPath)
			// Normalize to NFC
			relPath = norm.NFC.String(relPath)

			if d.IsDir() {
				if shouldDescend != nil && !shouldDescend(relPath) {
					return fs.SkipDir
				}
				// We generally don't yield directory entries in a file syncer, 
				// but the interface allows it. We'll skip directories for now.
				return nil
			}

			info, err := d.Info()
			if err != nil {
				return nil
			}

			entry := port.Entry{
				RelativePath: relPath,
				IsDir:        false,
				Size:         info.Size(),
				LastModified: info.ModTime(),
			}

			select {
			case <-ctx.Done():
				return ctx.Err()
			case entries <- entry:
			}

			return nil
		})

		if err != nil {
			errs <- err
		}
	}()

	return entries, errs
}

func (a *LocalDiskAdapter) Stat(ctx context.Context, path string) (port.Entry, error) {
	absPath, err := a.enforceScope(path)
	if err != nil {
		return port.Entry{}, err
	}
	info, err := os.Stat(absPath)
	if err != nil {
		return port.Entry{}, err
	}

	entry := port.Entry{
		RelativePath: filepath.Base(path), // Stat usually expects absolute path, relative path is just base
		IsDir:        info.IsDir(),
		Size:         info.Size(),
		LastModified: info.ModTime(),
	}

	// We don't automatically compute hash on Stat to keep it fast.
	// The sync engine can compute hashes using OpenReader if needed.
	return entry, nil
}

func (a *LocalDiskAdapter) OpenReader(ctx context.Context, path string) (io.ReadCloser, error) {
	absPath, err := a.enforceScope(path)
	if err != nil {
		return nil, err
	}
	return os.Open(absPath)
}

type atomicFileWriter struct {
	f              *os.File
	tempPath       string
	destPath       string
	closed         bool
	aborted        bool
	bytesSinceSync int64
}

func (a *atomicFileWriter) Write(p []byte) (n int, err error) {
	if a.aborted {
		return 0, os.ErrClosed
	}
	n, err = a.f.Write(p)
	if err == nil {
		a.bytesSinceSync += int64(n)
		// Force OS buffer flush every 16MB to keep the progress UI smooth
		// and prevent massive UI hangs during Close()
		if a.bytesSinceSync >= 16*1024*1024 {
			_ = a.f.Sync()
			a.bytesSinceSync = 0
		}
	}
	return n, err
}

func (a *atomicFileWriter) Close() error {
	if a.closed {
		return nil
	}
	a.closed = true

	if a.aborted {
		_ = a.f.Close()
		return os.Remove(a.tempPath)
	}

	syncErr := a.f.Sync()
	closeErr := a.f.Close()

	if syncErr != nil || closeErr != nil {
		_ = os.Remove(a.tempPath)
		if syncErr != nil {
			return syncErr
		}
		return closeErr
	}

	return os.Rename(a.tempPath, a.destPath)
}

func (a *atomicFileWriter) Abort() error {
	a.aborted = true
	return a.Close()
}

func (a *LocalDiskAdapter) OpenWriter(ctx context.Context, path string) (io.WriteCloser, error) {
	absPath, err := a.enforceScope(path)
	if err != nil {
		return nil, err
	}
	// Ensure the parent directory exists before opening writer
	dir := filepath.Dir(absPath)
	if err := os.MkdirAll(dir, 0755); err != nil { //nolint:errcheck
		return nil, err
	}
	
	tempPath := absPath + ".fs-tmp"
	f, err := os.OpenFile(tempPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return nil, err
	}
	
	return &atomicFileWriter{
		f:        f,
		tempPath: tempPath,
		destPath: absPath,
	}, nil
}

func (a *LocalDiskAdapter) SetModTime(ctx context.Context, path string, mtime time.Time) error {
	absPath, err := a.enforceScope(path)
	if err != nil {
		return err
	}
	return os.Chtimes(absPath, mtime, mtime)
}

func (a *LocalDiskAdapter) DeleteFile(ctx context.Context, path string) error {
	absPath, err := a.enforceScope(path)
	if err != nil {
		return err
	}
	return os.Remove(absPath)
}
