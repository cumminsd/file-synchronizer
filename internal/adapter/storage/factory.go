package storage

import (
	"fmt"
	"synchronizer/internal/port"
)

type DefaultStorageFactory struct{}

func NewDefaultStorageFactory() *DefaultStorageFactory {
	return &DefaultStorageFactory{}
}

func (f *DefaultStorageFactory) CreateAdapter(adapterType string) (port.StoragePort, error) {
	switch adapterType {
	case "local":
		return NewLocalDiskAdapter(), nil
	default:
		return nil, fmt.Errorf("unsupported storage type: %s", adapterType)
	}
}
