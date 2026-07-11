package storage

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"synchronizer/internal/port"
)

// S3API defines the subset of S3 client methods we use, for mockability.
type S3API interface {
	ListObjectsV2(ctx context.Context, params *s3.ListObjectsV2Input, optFns ...func(*s3.Options)) (*s3.ListObjectsV2Output, error)
	HeadObject(ctx context.Context, params *s3.HeadObjectInput, optFns ...func(*s3.Options)) (*s3.HeadObjectOutput, error)
	GetObject(ctx context.Context, params *s3.GetObjectInput, optFns ...func(*s3.Options)) (*s3.GetObjectOutput, error)
	DeleteObject(ctx context.Context, params *s3.DeleteObjectInput, optFns ...func(*s3.Options)) (*s3.DeleteObjectOutput, error)
}

// UploaderAPI defines the interface for the S3 uploader.
type UploaderAPI interface {
	//nolint:staticcheck
	Upload(ctx context.Context, input *s3.PutObjectInput, opts ...func(*manager.Uploader)) (*manager.UploadOutput, error)
}

// S3Adapter implements port.StoragePort for AWS S3.
type S3Adapter struct {
	client   S3API
	uploader UploaderAPI
	bucket   string
	prefix   string
}

// NewS3Adapter creates a new S3Adapter using the given AWS configuration and base path.
// The basePath should be in the format "s3://bucket-name/optional/prefix".
func NewS3Adapter(cfg aws.Config, basePath string) (*S3Adapter, error) {
	u, err := url.Parse(basePath)
	if err != nil {
		return nil, fmt.Errorf("invalid s3 base path: %w", err)
	}
	if u.Scheme != "s3" {
		return nil, fmt.Errorf("expected s3:// scheme, got %s", u.Scheme)
	}

	bucket := u.Host
	prefix := strings.TrimPrefix(u.Path, "/")

	client := s3.NewFromConfig(cfg)
	//nolint:staticcheck
	uploader := manager.NewUploader(client)

	return &S3Adapter{
		client:   client,
		uploader: uploader,
		bucket:   bucket,
		prefix:   prefix,
	}, nil
}

func (a *S3Adapter) Capabilities() port.CompareCapabilities {
	return port.CompareCapabilities{
		ModifiedTime:  false,
		ContentHash:   true,
		HashAlgorithm: "md5", // For non-multipart, ETag is MD5. Engine will handle fallback.
	}
}

func (a *S3Adapter) fullPath(relPath string) string {
	if a.prefix == "" {
		return relPath
	}
	return path.Join(a.prefix, relPath)
}

func (a *S3Adapter) Walk(ctx context.Context, shouldDescend func(relDir string) bool) (<-chan port.Entry, <-chan error) {
	entries := make(chan port.Entry, 100)
	errs := make(chan error, 1)

	go func() {
		defer close(entries)
		defer close(errs)

		var continuationToken *string
		prefix := a.prefix
		if prefix != "" && !strings.HasSuffix(prefix, "/") {
			prefix += "/"
		}

		for {
			out, err := a.client.ListObjectsV2(ctx, &s3.ListObjectsV2Input{
				Bucket:            aws.String(a.bucket),
				Prefix:            aws.String(prefix),
				ContinuationToken: continuationToken,
			})
			if err != nil {
				errs <- fmt.Errorf("failed to list s3 objects: %w", err)
				return
			}

			for _, obj := range out.Contents {
				// Skip directory markers
				if strings.HasSuffix(*obj.Key, "/") {
					continue
				}

				relPath := strings.TrimPrefix(*obj.Key, prefix)

				// Apply shouldDescend to parent directories
				if shouldDescend != nil {
					parts := strings.Split(path.Dir(relPath), "/")
					skip := false
					dirPath := ""
					for _, part := range parts {
						if part == "" || part == "." {
							continue
						}
						if dirPath == "" {
							dirPath = part
						} else {
							dirPath = dirPath + "/" + part
						}
						if !shouldDescend(dirPath) {
							skip = true
							break
						}
					}
					if skip {
						continue
					}
				}

				hash := ""
				if obj.ETag != nil {
					etag := strings.Trim(*obj.ETag, "\"")
					if !strings.Contains(etag, "-") {
						hash = etag
					}
				}

				var modTime time.Time
				if obj.LastModified != nil {
					modTime = *obj.LastModified
				}

				var size int64
				if obj.Size != nil {
					size = *obj.Size
				}

				entry := port.Entry{
					RelativePath: relPath,
					IsDir:        false,
					Size:         size,
					LastModified: modTime,
					Hash:         hash,
				}

				select {
				case <-ctx.Done():
					errs <- ctx.Err()
					return
				case entries <- entry:
				}
			}

			if out.IsTruncated != nil && *out.IsTruncated {
				continuationToken = out.NextContinuationToken
			} else {
				break
			}
		}
	}()

	return entries, errs
}

func (a *S3Adapter) Stat(ctx context.Context, relPath string) (port.Entry, error) {
	key := a.fullPath(relPath)
	out, err := a.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(a.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return port.Entry{}, fmt.Errorf("stat failed for %s: %w", relPath, err)
	}

	hash := ""
	if out.ETag != nil {
		etag := strings.Trim(*out.ETag, "\"")
		if !strings.Contains(etag, "-") {
			hash = etag
		}
	}

	var modTime time.Time
	if out.LastModified != nil {
		modTime = *out.LastModified
	}

	var size int64
	if out.ContentLength != nil {
		size = *out.ContentLength
	}

	return port.Entry{
		RelativePath: relPath,
		IsDir:        false,
		Size:         size,
		LastModified: modTime,
		Hash:         hash,
	}, nil
}

func (a *S3Adapter) OpenReader(ctx context.Context, relPath string) (io.ReadCloser, error) {
	key := a.fullPath(relPath)
	out, err := a.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(a.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to open reader for %s: %w", relPath, err)
	}
	return out.Body, nil
}

type s3WriteCloser struct {
	pw  *io.PipeWriter
	err chan error
}

func (w *s3WriteCloser) Write(p []byte) (n int, err error) {
	return w.pw.Write(p)
}

func (w *s3WriteCloser) Close() error {
	// Close pipe so the uploader knows the stream has ended
	if err := w.pw.Close(); err != nil {
		return err
	}
	// Wait for the upload background goroutine to complete
	return <-w.err
}

func (a *S3Adapter) OpenWriter(ctx context.Context, relPath string) (io.WriteCloser, error) {
	key := a.fullPath(relPath)
	pr, pw := io.Pipe()

	errCh := make(chan error, 1)

	go func() {
		// manager.Uploader handles multipart aborting cleanly if an error occurs
		_, err := a.uploader.Upload(ctx, &s3.PutObjectInput{
			Bucket: aws.String(a.bucket),
			Key:    aws.String(key),
			Body:   pr,
		})

		if err != nil {
			pr.CloseWithError(err)
		} else {
			_ = pr.Close()
		}
		errCh <- err
	}()

	w := &s3WriteCloser{
		pw:  pw,
		err: errCh,
	}
	return w, nil
}

func (a *S3Adapter) SetModTime(ctx context.Context, path string, mtime time.Time) error {
	// AWS S3 does not support explicitly setting the LastModified time.
	// It is always set to the upload time. We return nil to satisfy the interface.
	return nil
}

func (a *S3Adapter) DeleteFile(ctx context.Context, relPath string) error {
	key := a.fullPath(relPath)
	_, err := a.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(a.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("failed to delete file %s: %w", relPath, err)
	}
	return nil
}
