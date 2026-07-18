package port

import "context"

type SyncUseCase interface {
	Scan(ctx context.Context, source StoragePort, dest StoragePort, mapping Mapping, filters []FilterRule, syncMode string, opts ScanOptions) ([]PreviewItem, error)
	Execute(ctx context.Context, source StoragePort, dest StoragePort, items []PreviewItem, opts ExecuteOptions) error
}

type ScanOptions struct {
	CaseSensitivity string
	OnProgress func(sourceCount int, destCount int, phase string, totalComparisons int, srcCompleted int, dstCompleted int)
	OnHashing  func(side string, path string, bytesProcessed int64, totalBytes int64)
}

type PreviewOptions struct {
	Filters         []FilterRule
	CaseSensitivity string
	OnItemStart     func(item PreviewItem)
	OnItemDone      func(item PreviewItem, err error)
}

type ExecuteOptions struct {
	DryRun          bool
	Filters         []FilterRule
	CaseSensitivity string
	OnItemStart     func(item PreviewItem)
	OnProgress      func(item PreviewItem, err error)
	OnChunkProgress func(item PreviewItem, bytesCopied int64)
}
