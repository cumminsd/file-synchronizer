package storage

import (
	"context"
	"fmt"
	"io"
	"path"
	"strings"
	"time"

	"synchronizer/internal/port"
	"github.com/dropbox/dropbox-sdk-go-unofficial/v6/dropbox"
	"github.com/dropbox/dropbox-sdk-go-unofficial/v6/dropbox/files"
)

type DropboxAdapter struct {
	client files.Client
	base   string
}

func NewDropboxAdapter(token string, basePath string) *DropboxAdapter {
	config := dropbox.Config{
		Token: token,
	}
	return &DropboxAdapter{
		client: files.New(config),
		base:   basePath,
	}
}

func (a *DropboxAdapter) Capabilities() port.CompareCapabilities {
	return port.CompareCapabilities{
		ModifiedTime:  false, // We rely on content hash primarily
		ContentHash:   true,
		HashAlgorithm: "dropbox-content-hash",
	}
}

func (a *DropboxAdapter) resolve(relPath string) string {
	p := path.Join(a.base, relPath)
	p = strings.TrimPrefix(p, "/")
	if p == "" || p == "." {
		return ""
	}
	return "/" + p
}

func (a *DropboxAdapter) Walk(ctx context.Context, shouldDescend func(relDir string) bool) (<-chan port.Entry, <-chan error) {
	entryChan := make(chan port.Entry, 100)
	errChan := make(chan error, 1)

	go func() {
		defer close(entryChan)
		defer close(errChan)

		// Dropbox search isn't exactly like a traditional walk, but we can list_folder with recursive=true
		// However, shouldDescend is tricky with recursive=true. We can just list_folder non-recursive
		// and traverse manually.

		var walkDir func(dirPath string, relDir string) error
		walkDir = func(dirPath string, relDir string) error {
			arg := files.NewListFolderArg(dirPath)
			res, err := a.client.ListFolder(arg)
			if err != nil {
				return err
			}

			for {
				for _, entry := range res.Entries {
					var e port.Entry
					var isDir bool
					var entryRelPath string
					
					switch f := entry.(type) {
					case *files.FileMetadata:
						entryRelPath = path.Join(relDir, f.Name)
						e = port.Entry{
							RelativePath: entryRelPath,
							IsDir:        false,
							Size:         int64(f.Size),
							LastModified: time.Time(f.ServerModified),
							Hash:         f.ContentHash,
						}
					case *files.FolderMetadata:
						isDir = true
						entryRelPath = path.Join(relDir, f.Name)
						e = port.Entry{
							RelativePath: entryRelPath,
							IsDir:        true,
						}
					default:
						continue
					}

					select {
					case <-ctx.Done():
						return ctx.Err()
					case entryChan <- e:
					}

					if isDir {
						if shouldDescend == nil || shouldDescend(entryRelPath) {
							if err := walkDir(e.RelativePath, entryRelPath); err != nil {
								return err
							}
						}
					}
				}

				if !res.HasMore {
					break
				}

				contArg := files.NewListFolderContinueArg(res.Cursor)
				res, err = a.client.ListFolderContinue(contArg)
				if err != nil {
					return err
				}
			}
			return nil
		}

		if err := walkDir(a.resolve(""), ""); err != nil {
			errChan <- err
		}
	}()

	return entryChan, errChan
}

func (a *DropboxAdapter) Stat(ctx context.Context, relPath string) (port.Entry, error) {
	p := a.resolve(relPath)
	arg := files.NewGetMetadataArg(p)
	res, err := a.client.GetMetadata(arg)
	if err != nil {
		return port.Entry{}, err
	}

	switch f := res.(type) {
	case *files.FileMetadata:
		return port.Entry{
			RelativePath: relPath,
			IsDir:        false,
			Size:         int64(f.Size),
			LastModified: time.Time(f.ServerModified),
			Hash:         f.ContentHash,
		}, nil
	case *files.FolderMetadata:
		return port.Entry{
			RelativePath: relPath,
			IsDir:        true,
		}, nil
	}
	return port.Entry{}, fmt.Errorf("unknown metadata type")
}

func (a *DropboxAdapter) OpenReader(ctx context.Context, relPath string) (io.ReadCloser, error) {
	p := a.resolve(relPath)
	arg := files.NewDownloadArg(p)
	_, content, err := a.client.Download(arg)
	if err != nil {
		return nil, err
	}
	return content, nil
}

type dropboxWriter struct {
	client  files.Client
	path    string
	pr      *io.PipeReader
	pw      *io.PipeWriter
	errChan chan error
}

func (w *dropboxWriter) Write(p []byte) (n int, err error) {
	return w.pw.Write(p)
}

func (w *dropboxWriter) Close() error {
	err := w.pw.Close()
	uploadErr := <-w.errChan
	if uploadErr != nil {
		return uploadErr
	}
	return err
}

func (a *DropboxAdapter) OpenWriter(ctx context.Context, relPath string) (io.WriteCloser, error) {
	p := a.resolve(relPath)
	pr, pw := io.Pipe()

	w := &dropboxWriter{
		client:  a.client,
		path:    p,
		pr:      pr,
		pw:      pw,
		errChan: make(chan error, 1),
	}

	go func() {
		defer close(w.errChan)
		arg := files.NewUploadArg(w.path)
		arg.Mode = &files.WriteMode{Tagged: dropbox.Tagged{Tag: "overwrite"}}
		_, err := a.client.Upload(arg, pr)
		if err != nil {
			w.errChan <- err
		}
	}()

	return w, nil
}

func (a *DropboxAdapter) SetModTime(ctx context.Context, path string, mtime time.Time) error {
	// Dropbox sets mod time during upload, not as a separate operation
	return nil
}

func (a *DropboxAdapter) DeleteFile(ctx context.Context, relPath string) error {
	p := a.resolve(relPath)
	arg := files.NewDeleteArg(p)
	_, err := a.client.DeleteV2(arg)
	return err
}
