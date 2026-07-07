package port

import "context"

type SyncUseCase interface {
	Scan(ctx context.Context, source StoragePort, dest StoragePort, mapping Mapping) ([]PreviewItem, error)
	Execute(ctx context.Context, source StoragePort, dest StoragePort, items []PreviewItem, opts ExecuteOptions) error
}

type ExecuteOptions struct {
	DryRun     bool
	OnProgress func(item PreviewItem, err error)
}
