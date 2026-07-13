package storage

import (
	"context"
	"fmt"
	"synchronizer/internal/port"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"google.golang.org/api/option"
)

type DefaultStorageFactory struct{}

func NewDefaultStorageFactory() *DefaultStorageFactory {
	return &DefaultStorageFactory{}
}

func (f *DefaultStorageFactory) CreateAdapter(adapterType string, basePath string, creds map[string]string) (port.StoragePort, error) {
	switch adapterType {
	case "local", "external", "network":
		return NewLocalDiskAdapter(basePath), nil
	case "s3":
		cfg, err := config.LoadDefaultConfig(context.Background(),
			config.WithRegion(creds["region"]),
			config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(creds["access_key"], creds["secret_key"], "")),
		)
		if err != nil {
			return nil, fmt.Errorf("failed to load aws config: %v", err)
		}
		if endpoint, ok := creds["endpoint"]; ok && endpoint != "" {
			//nolint:staticcheck
			cfg.EndpointResolverWithOptions = aws.EndpointResolverWithOptionsFunc(
				func(service, region string, options ...interface{}) (aws.Endpoint, error) {
					return aws.Endpoint{URL: endpoint}, nil
				})
		}
		return NewS3Adapter(cfg, basePath)
	case "googledrive":
		var opts []option.ClientOption
		// If credentials json is provided via credentials mapping (simplified for now)
		if credJSON := creds["credentials_json"]; credJSON != "" {
			//nolint:staticcheck
			opts = append(opts, option.WithCredentialsJSON([]byte(credJSON)))
		} else if token := creds["access_token"]; token != "" {
			// Using static token is not ideal but possible if OAuth was done elsewhere
			// Or we just expect service account json for simplicity now
			return nil, fmt.Errorf("google drive requires credentials_json")
		}
		return NewGoogleDriveAdapter(context.Background(), basePath, opts...)
	case "dropbox":
		token := creds["access_token"]
		if token == "" {
			return nil, fmt.Errorf("dropbox requires access_token")
		}
		return NewDropboxAdapter(token, basePath), nil
	default:
		return nil, fmt.Errorf("unsupported storage type: %s", adapterType)
	}
}
