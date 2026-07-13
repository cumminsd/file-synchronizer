package port

import (
	"context"
	"io"
	"time"
)

type CompareCapabilities struct {
	ModifiedTime  bool
	ContentHash   bool
	HashAlgorithm string
}

type Entry struct {
	RelativePath string
	IsDir        bool
	Size         int64
	LastModified time.Time
	Hash         string
}

type StoragePort interface {
	Capabilities() CompareCapabilities
	Walk(ctx context.Context, shouldDescend func(relDir string) bool) (<-chan Entry, <-chan error)
	Stat(ctx context.Context, path string) (Entry, error)
	OpenReader(ctx context.Context, path string) (io.ReadCloser, error)
	OpenWriter(ctx context.Context, path string) (io.WriteCloser, error)
	SetModTime(ctx context.Context, path string, mtime time.Time) error
	DeleteFile(ctx context.Context, path string) error
}

type StorageFactory interface {
	CreateAdapter(adapterType string, basePath string, credentials map[string]string) (StoragePort, error)
}
