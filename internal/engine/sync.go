package engine

import (
	"context"
	"io"
	"sort"

	"synchronizer/internal/port"
)

type SyncEngine struct {
}



func NewSyncEngine() *SyncEngine {
	return &SyncEngine{}
}

// Scan compares the source and destination storage and returns a list of PreviewItems
func (e *SyncEngine) Scan(ctx context.Context, source port.StoragePort, dest port.StoragePort, mapping port.Mapping, filters []port.FilterRule) ([]port.PreviewItem, error) {
	// A real implementation would walk both trees concurrently and merge the results.
	// For now, we will do a simplified memory-hungry version for the test.
	
	matcher := NewFilterMatcher(filters)

	shouldDescend := func(relDir string) bool {
		return matcher.ShouldDescend(relDir)
	}
	
	srcCh, srcErrs := source.Walk(ctx, mapping.SourcePath, shouldDescend)
	dstCh, dstErrs := dest.Walk(ctx, mapping.DestinationPath, shouldDescend)
	
	srcFiles := make(map[string]port.Entry)
	dstFiles := make(map[string]port.Entry)
	
	// Drain source
	for {
		select {
		case err, ok := <-srcErrs:
			if ok && err != nil {
				return nil, err
			}
			srcErrs = nil
		case entry, ok := <-srcCh:
			if !ok {
				srcCh = nil
			} else {
				srcFiles[entry.RelativePath] = entry
			}
		}
		if srcErrs == nil && srcCh == nil {
			break
		}
	}
	
	// Drain dest
	for {
		select {
		case err, ok := <-dstErrs:
			if ok && err != nil {
				return nil, err
			}
			dstErrs = nil
		case entry, ok := <-dstCh:
			if !ok {
				dstCh = nil
			} else {
				dstFiles[entry.RelativePath] = entry
			}
		}
		if dstErrs == nil && dstCh == nil {
			break
		}
	}
	
	var items []port.PreviewItem
	
	// Compare source against dest
	for path, srcEntry := range srcFiles {
		if !matcher.ShouldInclude(path) {
			continue
		}
		
		dstEntry, exists := dstFiles[path]
		
		item := port.PreviewItem{
			MappingID:           mapping.ID,
			RelativePath:        path,
			SizeBytes:           srcEntry.Size,
			SourceModified:      &srcEntry.LastModified,
		}
		
		if !exists {
			item.Status = "new"
			item.ProposedAction = "copy_to_dest"
		} else {
			item.DestinationModified = &dstEntry.LastModified
			
			// Compare logic
			isDifferent := false
			if mapping.ComparisonStrategy == "size_and_date" {
				if srcEntry.Size != dstEntry.Size || !srcEntry.LastModified.Equal(dstEntry.LastModified) {
					isDifferent = true
				}
			}
			
			if isDifferent {
				item.Status = "different"
				// Normally we'd check if dest is newer for conflicts, but keep it simple for now
				if srcEntry.LastModified.After(dstEntry.LastModified) {
					item.ProposedAction = "copy_to_dest"
				} else {
					item.ProposedAction = "conflict"
					item.Status = "conflict"
				}
			} else {
				item.Status = "unchanged"
				item.ProposedAction = "skip"
			}
		}
		
		item.ChosenAction = item.ProposedAction
		if item.Status != "unchanged" {
			items = append(items, item)
		}
	}
	
	// Check for files only in dest (deleted in source)
	for path, dstEntry := range dstFiles {
		if !matcher.ShouldInclude(path) {
			continue
		}
		
		if _, exists := srcFiles[path]; !exists {
			item := port.PreviewItem{
				MappingID:           mapping.ID,
				RelativePath:        path,
				SizeBytes:           dstEntry.Size,
				DestinationModified: &dstEntry.LastModified,
				Status:              "deleted",
				ProposedAction:      "delete_dest",
			}
			item.ChosenAction = item.ProposedAction
			items = append(items, item)
		}
	}
	
	return items, nil
}

// Execute applies a plan of PreviewItems against the storage ports
func (e *SyncEngine) Execute(ctx context.Context, source port.StoragePort, dest port.StoragePort, items []port.PreviewItem, opts port.ExecuteOptions) error {
	// Prioritize deletes to free up disk space before copies
	sort.SliceStable(items, func(i, j int) bool {
		isDeleteI := items[i].ChosenAction == "delete_dest" || items[i].ChosenAction == "delete_source"
		isDeleteJ := items[j].ChosenAction == "delete_dest" || items[j].ChosenAction == "delete_source"
		if isDeleteI && !isDeleteJ {
			return true
		}
		return false
	})

	for _, item := range items {
		// Check context cancellation
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		
		if opts.DryRun {
			// In dry run, we skip all actual mutations.
			if opts.OnProgress != nil {
				opts.OnProgress(item, nil)
			}
			continue
		}
		
		var opErr error
		switch item.ChosenAction {
		case "copy_to_dest":
			opErr = e.copyFile(ctx, source, dest, item.RelativePath)
		case "delete_dest":
			opErr = dest.DeleteFile(ctx, item.RelativePath)
		case "copy_to_source":
			opErr = e.copyFile(ctx, dest, source, item.RelativePath)
		case "delete_source":
			opErr = source.DeleteFile(ctx, item.RelativePath)
		case "skip", "conflict":
			// Do nothing
		}
		
		if opts.OnProgress != nil {
			opts.OnProgress(item, opErr)
		}
		
		if opErr != nil {
			return opErr
		}
	}
	return nil
}

func (e *SyncEngine) copyFile(ctx context.Context, srcStorage port.StoragePort, dstStorage port.StoragePort, path string) error {
	reader, err := srcStorage.OpenReader(ctx, path)
	if err != nil {
		return err
	}
	defer reader.Close()
	
	writer, err := dstStorage.OpenWriter(ctx, path)
	if err != nil {
		return err
	}
	
	// Context-aware copy loop
	buf := make([]byte, 32*1024)
	for {
		select {
		case <-ctx.Done():
			writer.Close()
			return ctx.Err()
		default:
		}
		
		n, err := reader.Read(buf)
		if n > 0 {
			_, wErr := writer.Write(buf[:n])
			if wErr != nil {
				writer.Close()
				return wErr
			}
		}
		if err != nil {
			writer.Close()
			if err == io.EOF {
				return nil
			}
			return err
		}
	}
}
