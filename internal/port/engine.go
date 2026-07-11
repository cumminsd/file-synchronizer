package port

import "context"

type SyncUseCase interface {
	Scan(ctx context.Context, source StoragePort, dest StoragePort, mapping Mapping, filters []FilterRule, syncMode string) ([]PreviewItem, error)
	Execute(ctx context.Context, source StoragePort, dest StoragePort, items []PreviewItem, opts ExecuteOptions) error
}

type ExecuteOptions struct {
	DryRun          bool
	OnItemStart     func(item PreviewItem)
	OnProgress      func(item PreviewItem, err error)
	OnChunkProgress func(item PreviewItem, bytesCopied int64)
}
