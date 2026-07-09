package storage

import (
	"fmt"
	"synchronizer/internal/port"
)

type DefaultStorageFactory struct{}

func NewDefaultStorageFactory() *DefaultStorageFactory {
	return &DefaultStorageFactory{}
}

func (f *DefaultStorageFactory) CreateAdapter(adapterType string, basePath string) (port.StoragePort, error) {
	switch adapterType {
	case "local", "external", "network":
		return NewLocalDiskAdapter(basePath), nil
	default:
		return nil, fmt.Errorf("unsupported storage type: %s", adapterType)
	}
}
