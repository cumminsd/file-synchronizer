package storage

import (
	"context"
	"fmt"
	"io"
	"path"
	"strings"
	"time"

	"synchronizer/internal/port"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

type GoogleDriveAdapter struct {
	srv      *drive.Service
	rootId   string
	idCache  map[string]string // path -> id
	dirCache map[string]bool   // path -> isDir
}

func NewGoogleDriveAdapter(ctx context.Context, rootId string, opts ...option.ClientOption) (*GoogleDriveAdapter, error) {
	srv, err := drive.NewService(ctx, opts...)
	if err != nil {
		return nil, err
	}
	return &GoogleDriveAdapter{
		srv:      srv,
		rootId:   rootId,
		idCache:  make(map[string]string),
		dirCache: make(map[string]bool),
	}, nil
}

func (a *GoogleDriveAdapter) Capabilities() port.CompareCapabilities {
	return port.CompareCapabilities{
		ModifiedTime:  false,
		ContentHash:   true,
		HashAlgorithm: "md5",
	}
}

func (a *GoogleDriveAdapter) resolvePath(ctx context.Context, relPath string) (string, bool, error) {
	relPath = strings.TrimPrefix(relPath, "/")
	if relPath == "" || relPath == "." {
		return a.rootId, true, nil
	}

	if id, ok := a.idCache[relPath]; ok {
		return id, a.dirCache[relPath], nil
	}

	dir, file := path.Split(relPath)
	dir = strings.TrimSuffix(dir, "/")

	parentId, isDir, err := a.resolvePath(ctx, dir)
	if err != nil {
		return "", false, err
	}
	if !isDir {
		return "", false, fmt.Errorf("parent is not a directory: %s", dir)
	}

	q := fmt.Sprintf("'%s' in parents and name = '%s' and trashed = false", parentId, strings.ReplaceAll(file, "'", `\'`))
	list, err := a.srv.Files.List().Q(q).Fields("files(id, mimeType)").Context(ctx).Do()
	if err != nil {
		return "", false, err
	}
	if len(list.Files) == 0 {
		return "", false, fmt.Errorf("file not found: %s", relPath)
	}

	f := list.Files[0]
	isFDir := f.MimeType == "application/vnd.google-apps.folder"
	a.idCache[relPath] = f.Id
	a.dirCache[relPath] = isFDir

	return f.Id, isFDir, nil
}

func (a *GoogleDriveAdapter) Walk(ctx context.Context, shouldDescend func(relDir string) bool) (<-chan port.Entry, <-chan error) {
	entryChan := make(chan port.Entry, 100)
	errChan := make(chan error, 1)

	go func() {
		defer close(entryChan)
		defer close(errChan)

		var walkDir func(dirId string, dirPath string) error
		walkDir = func(dirId string, dirPath string) error {
			pageToken := ""
			for {
				q := fmt.Sprintf("'%s' in parents and trashed = false", dirId)
				req := a.srv.Files.List().Q(q).Fields("nextPageToken, files(id, name, mimeType, size, modifiedTime, md5Checksum)").Context(ctx)
				if pageToken != "" {
					req = req.PageToken(pageToken)
				}
				list, err := req.Do()
				if err != nil {
					return err
				}

				for _, f := range list.Files {
					fPath := path.Join(dirPath, f.Name)
					isDir := f.MimeType == "application/vnd.google-apps.folder"
					
					a.idCache[fPath] = f.Id
					a.dirCache[fPath] = isDir

					var modTime time.Time
					if f.ModifiedTime != "" {
						modTime, _ = time.Parse(time.RFC3339, f.ModifiedTime)
					}

					entry := port.Entry{
						RelativePath: fPath,
						IsDir:        isDir,
						Size:         f.Size,
						LastModified: modTime,
						Hash:         f.Md5Checksum,
					}

					select {
					case <-ctx.Done():
						return ctx.Err()
					case entryChan <- entry:
					}

					if isDir {
						if shouldDescend == nil || shouldDescend(fPath) {
							if err := walkDir(f.Id, fPath); err != nil {
								return err
							}
						}
					}
				}

				pageToken = list.NextPageToken
				if pageToken == "" {
					break
				}
			}
			return nil
		}

		if err := walkDir(a.rootId, ""); err != nil {
			errChan <- err
		}
	}()

	return entryChan, errChan
}

func (a *GoogleDriveAdapter) Stat(ctx context.Context, relPath string) (port.Entry, error) {
	id, isDir, err := a.resolvePath(ctx, relPath)
	if err != nil {
		return port.Entry{}, err
	}

	f, err := a.srv.Files.Get(id).Fields("id, name, mimeType, size, modifiedTime, md5Checksum").Context(ctx).Do()
	if err != nil {
		return port.Entry{}, err
	}

	var modTime time.Time
	if f.ModifiedTime != "" {
		modTime, _ = time.Parse(time.RFC3339, f.ModifiedTime)
	}

	return port.Entry{
		RelativePath: relPath,
		IsDir:        isDir,
		Size:         f.Size,
		LastModified: modTime,
		Hash:         f.Md5Checksum,
	}, nil
}

func (a *GoogleDriveAdapter) OpenReader(ctx context.Context, relPath string) (io.ReadCloser, error) {
	id, isDir, err := a.resolvePath(ctx, relPath)
	if err != nil {
		return nil, err
	}
	if isDir {
		return nil, fmt.Errorf("cannot read directory: %s", relPath)
	}

	res, err := a.srv.Files.Get(id).Context(ctx).Download()
	if err != nil {
		return nil, err
	}

	return res.Body, nil
}

type driveWriter struct {
	srv     *drive.Service
	id      string
	name    string
	parents []string
	pr      *io.PipeReader
	pw      *io.PipeWriter
	errChan chan error
}

func (w *driveWriter) Write(p []byte) (n int, err error) {
	return w.pw.Write(p)
}

func (w *driveWriter) Close() error {
	err := w.pw.Close()
	uploadErr := <-w.errChan
	if uploadErr != nil {
		return uploadErr
	}
	return err
}

func (a *GoogleDriveAdapter) OpenWriter(ctx context.Context, relPath string) (io.WriteCloser, error) {
	id, _, err := a.resolvePath(ctx, relPath)
	exists := err == nil

	var parentId string
	if !exists {
		dir, _ := path.Split(relPath)
		dir = strings.TrimSuffix(dir, "/")
		pId, pIsDir, pErr := a.resolvePath(ctx, dir)
		if pErr != nil {
			return nil, fmt.Errorf("parent directory not found: %s", dir)
		}
		if !pIsDir {
			return nil, fmt.Errorf("parent is not a directory: %s", dir)
		}
		parentId = pId
	}

	pr, pw := io.Pipe()

	w := &driveWriter{
		srv:     a.srv,
		id:      id,
		name:    path.Base(relPath),
		parents: []string{parentId},
		pr:      pr,
		pw:      pw,
		errChan: make(chan error, 1),
	}

	go func() {
		defer close(w.errChan)
		
		f := &drive.File{Name: w.name}
		var err error
		if exists {
			_, err = a.srv.Files.Update(w.id, f).Media(pr).Context(ctx).Do()
		} else {
			f.Parents = w.parents
			_, err = a.srv.Files.Create(f).Media(pr).Context(ctx).Do()
		}
		
		if !exists && err == nil {
			delete(a.idCache, relPath)
			delete(a.dirCache, relPath)
		}

		if err != nil {
			w.errChan <- err
		}
	}()

	return w, nil
}

func (a *GoogleDriveAdapter) SetModTime(ctx context.Context, path string, mtime time.Time) error {
	// Google Drive allows updating modifiedTime, but currently unsupported in our writer.
	return nil
}

func (a *GoogleDriveAdapter) DeleteFile(ctx context.Context, relPath string) error {
	id, isDir, err := a.resolvePath(ctx, relPath)
	if err != nil {
		return err
	}
	if isDir {
		return fmt.Errorf("cannot delete directory: %s", relPath)
	}

	err = a.srv.Files.Delete(id).Context(ctx).Do()
	if err == nil {
		delete(a.idCache, relPath)
		delete(a.dirCache, relPath)
	}
	return err
}
