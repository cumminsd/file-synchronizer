package storage

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/s3/manager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"

	"synchronizer/internal/port"
)

type mockS3API struct {
	listObjectsV2Fn func(*s3.ListObjectsV2Input) (*s3.ListObjectsV2Output, error)
	headObjectFn    func(*s3.HeadObjectInput) (*s3.HeadObjectOutput, error)
	getObjectFn     func(*s3.GetObjectInput) (*s3.GetObjectOutput, error)
	deleteObjectFn  func(*s3.DeleteObjectInput) (*s3.DeleteObjectOutput, error)
}

func (m *mockS3API) ListObjectsV2(ctx context.Context, params *s3.ListObjectsV2Input, optFns ...func(*s3.Options)) (*s3.ListObjectsV2Output, error) {
	if m.listObjectsV2Fn != nil {
		return m.listObjectsV2Fn(params)
	}
	return nil, errors.New("not implemented")
}

func (m *mockS3API) HeadObject(ctx context.Context, params *s3.HeadObjectInput, optFns ...func(*s3.Options)) (*s3.HeadObjectOutput, error) {
	if m.headObjectFn != nil {
		return m.headObjectFn(params)
	}
	return nil, errors.New("not implemented")
}

func (m *mockS3API) GetObject(ctx context.Context, params *s3.GetObjectInput, optFns ...func(*s3.Options)) (*s3.GetObjectOutput, error) {
	if m.getObjectFn != nil {
		return m.getObjectFn(params)
	}
	return nil, errors.New("not implemented")
}

func (m *mockS3API) DeleteObject(ctx context.Context, params *s3.DeleteObjectInput, optFns ...func(*s3.Options)) (*s3.DeleteObjectOutput, error) {
	if m.deleteObjectFn != nil {
		return m.deleteObjectFn(params)
	}
	return nil, errors.New("not implemented")
}

type mockUploader struct {
	uploadFn func(*s3.PutObjectInput) (*manager.UploadOutput, error)
}

//nolint:staticcheck
func (m *mockUploader) Upload(ctx context.Context, input *s3.PutObjectInput, opts ...func(*manager.Uploader)) (*manager.UploadOutput, error) {
	if m.uploadFn != nil {
		return m.uploadFn(input)
	}
	return nil, errors.New("not implemented")
}

func TestS3Adapter_Capabilities(t *testing.T) {
	adapter := &S3Adapter{}
	caps := adapter.Capabilities()
	if caps.ModifiedTime != false {
		t.Errorf("Expected ModifiedTime to be false")
	}
	if caps.ContentHash != true {
		t.Errorf("Expected ContentHash to be true")
	}
	if caps.HashAlgorithm != "md5" {
		t.Errorf("Expected HashAlgorithm to be md5")
	}
}

func TestS3Adapter_Walk(t *testing.T) {
	mockAPI := &mockS3API{
		listObjectsV2Fn: func(input *s3.ListObjectsV2Input) (*s3.ListObjectsV2Output, error) {
			if *input.Bucket != "mybucket" {
				t.Errorf("Expected bucket mybucket, got %s", *input.Bucket)
			}
			return &s3.ListObjectsV2Output{
				Contents: []types.Object{
					{
						Key:          aws.String("prefix/file1.txt"),
						Size:         aws.Int64(100),
						ETag:         aws.String("\"d41d8cd98f00b204e9800998ecf8427e\""),
						LastModified: aws.Time(time.Now()),
					},
					{
						Key:          aws.String("prefix/dir/"),
						Size:         aws.Int64(0),
					},
					{
						Key:          aws.String("prefix/dir/file2.txt"),
						Size:         aws.Int64(200),
						ETag:         aws.String("\"multipart-1\""),
					},
				},
				IsTruncated: aws.Bool(false),
			}, nil
		},
	}

	adapter := &S3Adapter{
		client: mockAPI,
		bucket: "mybucket",
		prefix: "prefix",
	}

	entriesCh, errCh := adapter.Walk(context.Background(), nil)

	entries := []port.Entry{}
	for e := range entriesCh {
		entries = append(entries, e)
	}

	err := <-errCh
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if len(entries) != 2 {
		t.Fatalf("Expected 2 entries, got %d", len(entries))
	}

	if entries[0].RelativePath != "file1.txt" || entries[0].Size != 100 || entries[0].Hash != "d41d8cd98f00b204e9800998ecf8427e" {
		t.Errorf("Unexpected entry 0: %+v", entries[0])
	}

	if entries[1].RelativePath != "dir/file2.txt" || entries[1].Size != 200 || entries[1].Hash != "" {
		t.Errorf("Unexpected entry 1: %+v", entries[1])
	}
}

func TestS3Adapter_Stat(t *testing.T) {
	mockAPI := &mockS3API{
		headObjectFn: func(input *s3.HeadObjectInput) (*s3.HeadObjectOutput, error) {
			if *input.Key != "prefix/file.txt" {
				t.Errorf("Unexpected key: %s", *input.Key)
			}
			return &s3.HeadObjectOutput{
				ContentLength: aws.Int64(500),
				ETag:          aws.String("\"md5hash\""),
				LastModified:  aws.Time(time.Now()),
			}, nil
		},
	}

	adapter := &S3Adapter{
		client: mockAPI,
		bucket: "mybucket",
		prefix: "prefix",
	}

	entry, err := adapter.Stat(context.Background(), "file.txt")
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if entry.Size != 500 || entry.Hash != "md5hash" {
		t.Errorf("Unexpected entry: %+v", entry)
	}
}

func TestS3Adapter_OpenWriter(t *testing.T) {
	mockUploader := &mockUploader{
		uploadFn: func(input *s3.PutObjectInput) (*manager.UploadOutput, error) {
			if *input.Key != "prefix/newfile.txt" {
				t.Errorf("Unexpected key: %s", *input.Key)
			}
			bodyBytes, err := io.ReadAll(input.Body)
			if err != nil {
				t.Fatalf("Failed to read body: %v", err)
			}
			if string(bodyBytes) != "test content" {
				t.Errorf("Unexpected body: %s", string(bodyBytes))
			}
			return &manager.UploadOutput{}, nil
		},
	}

	adapter := &S3Adapter{
		uploader: mockUploader,
		bucket:   "mybucket",
		prefix:   "prefix",
	}

	writer, err := adapter.OpenWriter(context.Background(), "newfile.txt")
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	n, err := writer.Write([]byte("test content"))
	if err != nil {
		t.Fatalf("Unexpected write error: %v", err)
	}
	if n != 12 {
		t.Errorf("Unexpected write count: %d", n)
	}

	err = writer.Close()
	if err != nil {
		t.Fatalf("Unexpected close error: %v", err)
	}
}

func TestS3Adapter_DeleteFile(t *testing.T) {
	deleted := false
	mockAPI := &mockS3API{
		deleteObjectFn: func(input *s3.DeleteObjectInput) (*s3.DeleteObjectOutput, error) {
			deleted = true
			if *input.Key != "prefix/delete.txt" {
				t.Errorf("Unexpected key: %s", *input.Key)
			}
			return &s3.DeleteObjectOutput{}, nil
		},
	}

	adapter := &S3Adapter{
		client: mockAPI,
		bucket: "mybucket",
		prefix: "prefix",
	}

	err := adapter.DeleteFile(context.Background(), "delete.txt")
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if !deleted {
		t.Errorf("DeleteObject was not called")
	}
}
