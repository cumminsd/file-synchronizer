package engine

import (
	"context"
	"io"
	"sort"
	"strconv"
	"time"

	"synchronizer/internal/port"
)

type SyncEngine struct {
	statePort port.StatePort
}

func NewSyncEngine(statePort port.StatePort) *SyncEngine {
	return &SyncEngine{
		statePort: statePort,
	}
}

// Scan compares the source and destination storage and returns a list of PreviewItems
func (e *SyncEngine) Scan(ctx context.Context, source port.StoragePort, dest port.StoragePort, mapping port.Mapping, filters []port.FilterRule, syncMode string) ([]port.PreviewItem, error) {
	matcher := NewFilterMatcher(filters)

	srcCh, srcErrs := source.Walk(ctx, matcher.ShouldDescend)
	dstCh, dstErrs := dest.Walk(ctx, matcher.ShouldDescend)
	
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

	statesList, err := e.statePort.GetAllFileStates(mapping.ID)
	if err != nil {
		return nil, err
	}

	type fileStatePair struct {
		source *port.FileState
		dest   *port.FileState
	}
	knownStates := make(map[string]*fileStatePair)
	for i := range statesList {
		s := &statesList[i]
		pair, ok := knownStates[s.RelativePath]
		if !ok {
			pair = &fileStatePair{}
			knownStates[s.RelativePath] = pair
		}
		//nolint:staticcheck
		if s.Side == "source" {
			pair.source = s
		} else if s.Side == "dest" {
			pair.dest = s
		}
	}

	isChanged := func(current port.Entry, state *port.FileState, cap port.CompareCapabilities) bool {
		if state == nil {
			return true
		}
		
		if current.Size != state.SizeBytes {
			return true
		}
		
		if mapping.ComparisonStrategy == "size_only" {
			return false
		}
		
		if mapping.ComparisonStrategy == "checksum" {
			if current.Hash != "" && state.Checksum != nil && *state.Checksum != "" {
				return current.Hash != *state.Checksum
			}
			// If we lack the hash, assume it changed to force a re-evaluation
			return true
		}
		
		// Default to size_and_date
		if cap.ModifiedTime {
			diff := current.LastModified.Sub(state.LastModified).Seconds()
			if diff < -2.0 || diff > 2.0 {
				return true
			}
		}
		return false
	}

	allPaths := make(map[string]bool)
	for p := range srcFiles {
		allPaths[p] = true
	}
	for p := range dstFiles {
		allPaths[p] = true
	}
	for p := range knownStates {
		allPaths[p] = true
	}

	for path := range allPaths {
		if !matcher.ShouldInclude(path) {
			continue
		}

		srcEntry, srcExists := srcFiles[path]
		dstEntry, dstExists := dstFiles[path]

		var srcState, dstState *port.FileState
		if pair := knownStates[path]; pair != nil {
			srcState = pair.source
			dstState = pair.dest
		}

		srcChanged := false
		if srcExists {
			srcChanged = isChanged(srcEntry, srcState, source.Capabilities())
		} else if srcState != nil {
			srcChanged = true
		}

		dstChanged := false
		if dstExists {
			dstChanged = isChanged(dstEntry, dstState, dest.Capabilities())
		} else if dstState != nil {
			dstChanged = true
		}

		if !srcExists && !dstExists {
			continue
		}

		item := port.PreviewItem{
			MappingID:    mapping.ID,
			RelativePath: path,
		}
		if srcExists {
			item.SizeBytes = srcEntry.Size
			item.SourceSizeBytes = srcEntry.Size
			item.SourceModified = &srcEntry.LastModified
		} else if dstExists {
			item.SizeBytes = dstEntry.Size
		}
		if dstExists {
			item.DestinationSizeBytes = dstEntry.Size
			item.DestinationModified = &dstEntry.LastModified
		}

		if syncMode == "mirror" || syncMode == "backup" {
			if srcExists && dstExists {
				different := false
				if srcEntry.Size != dstEntry.Size {
					different = true
				} else {
					diff := srcEntry.LastModified.Sub(dstEntry.LastModified).Seconds()
					if diff < -2.0 || diff > 2.0 {
						different = true
					}
				}
				if different {
					item.ProposedAction = "copy_to_dest"
					item.Status = "different"
				} else {
					item.ProposedAction = "skip"
					item.Status = "unchanged"
				}
			} else if srcExists && !dstExists {
				item.ProposedAction = "copy_to_dest"
				item.Status = "new"
			} else if !srcExists && dstExists {
				if syncMode == "backup" {
					item.ProposedAction = "skip"
					item.Status = "ignored"
				} else {
					item.ProposedAction = "delete_dest"
					item.Status = "deleted"
				}
			}
		} else {
			if srcExists && dstExists {
				if srcChanged && dstChanged {
					item.ProposedAction = "conflict"
					item.Status = "conflict"
				} else if srcChanged && !dstChanged {
					item.ProposedAction = "copy_to_dest"
					item.Status = "different"
				} else if !srcChanged && dstChanged {
					item.ProposedAction = "copy_to_source"
					item.Status = "different"
				} else {
					item.ProposedAction = "skip"
					item.Status = "unchanged"
				}
			} else if srcExists && !dstExists {
				if dstChanged {
					if srcChanged {
						item.ProposedAction = "conflict"
						item.Status = "conflict"
					} else {
						item.ProposedAction = "delete_source"
						item.Status = "deleted"
					}
				} else {
					item.ProposedAction = "copy_to_dest"
					item.Status = "new"
				}
			} else if !srcExists && dstExists {
				if srcChanged {
					if dstChanged {
						item.ProposedAction = "conflict"
						item.Status = "conflict"
					} else {
						item.ProposedAction = "delete_dest"
						item.Status = "deleted"
					}
				} else {
					item.ProposedAction = "copy_to_source"
					item.Status = "new"
				}
			}
		}

		item.ChosenAction = item.ProposedAction
		items = append(items, item)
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

	retryCount := 3 // Default
	retrySetting, err := e.statePort.GetSetting("app.transferRetries")
	if err == nil && retrySetting != "" {
		if c, err := strconv.Atoi(retrySetting); err == nil && c >= 0 {
			retryCount = c
		}
	}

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
		
		if opts.OnItemStart != nil {
			opts.OnItemStart(item)
		}

		var opErr error
		switch item.ChosenAction {
		case "copy_to_dest":
			opErr = e.copyWithRetry(ctx, source, dest, item, item.SourceModified, retryCount, opts)
		case "delete_dest":
			opErr = dest.DeleteFile(ctx, item.RelativePath)
		case "copy_to_source":
			opErr = e.copyWithRetry(ctx, dest, source, item, item.DestinationModified, retryCount, opts)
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

		//nolint:staticcheck
		if item.ChosenAction == "copy_to_dest" || item.ChosenAction == "copy_to_source" {
			srcStat, err1 := source.Stat(ctx, item.RelativePath)
			dstStat, err2 := dest.Stat(ctx, item.RelativePath)
			if err1 == nil && err2 == nil {
				now := time.Now()
				states := []port.FileState{
					{
						MappingID:    item.MappingID,
						Side:         "source",
						RelativePath: item.RelativePath,
						SizeBytes:    srcStat.Size,
						LastModified: srcStat.LastModified,
						SyncedAt:     now,
					},
					{
						MappingID:    item.MappingID,
						Side:         "dest",
						RelativePath: item.RelativePath,
						SizeBytes:    dstStat.Size,
						LastModified: dstStat.LastModified,
						SyncedAt:     now,
					},
				}
				_ = e.statePort.SaveFileStates(states)
			}
		} else if item.ChosenAction == "delete_dest" || item.ChosenAction == "delete_source" {
			_ = e.statePort.DeleteFileState(item.MappingID, "source", item.RelativePath)
			_ = e.statePort.DeleteFileState(item.MappingID, "dest", item.RelativePath)
		}
	}
	return nil
}

type progressWriter struct {
	item        port.PreviewItem
	bytesCopied int64
	onProgress  func(item port.PreviewItem, bytesCopied int64)
}

func (pw *progressWriter) Write(p []byte) (n int, err error) {
	n = len(p)
	pw.bytesCopied += int64(n)
	if pw.onProgress != nil {
		pw.onProgress(pw.item, pw.bytesCopied)
	}
	return n, nil
}

func (e *SyncEngine) copyFile(ctx context.Context, srcStorage port.StoragePort, dstStorage port.StoragePort, item port.PreviewItem, mtime *time.Time, opts port.ExecuteOptions) error {
	reader, err := srcStorage.OpenReader(ctx, item.RelativePath)
	if err != nil {
		return err
	}
	defer func() { _ = reader.Close() }()
	
	writer, err := dstStorage.OpenWriter(ctx, item.RelativePath)
	if err != nil {
		return err
	}
	
	abortWriter := func() {
		if aw, ok := writer.(interface{ Abort() error }); ok {
			_ = aw.Abort()
		} else {
			_ = writer.Close()
		}
	}
	
	pw := &progressWriter{
		item:       item,
		onProgress: opts.OnChunkProgress,
	}
	progressReader := io.TeeReader(reader, pw)

	// Context-aware copy loop
	buf := make([]byte, 32*1024)
	for {
		select {
		case <-ctx.Done():
			abortWriter()
			return ctx.Err()
		default:
		}
		
		n, err := progressReader.Read(buf)
		if n > 0 {
			_, wErr := writer.Write(buf[:n])
			if wErr != nil {
				abortWriter()
				return wErr
			}
		}
		if err != nil {
			if err == io.EOF {
				wErr := writer.Close() // Successful finish
				if wErr == nil && mtime != nil {
					_ = dstStorage.SetModTime(ctx, item.RelativePath, *mtime)
				}
				return wErr
			}
			abortWriter()
			return err
		}
	}
}

func (e *SyncEngine) copyWithRetry(ctx context.Context, srcStorage port.StoragePort, dstStorage port.StoragePort, item port.PreviewItem, mtime *time.Time, retries int, opts port.ExecuteOptions) error {
	var err error
	for attempt := 0; attempt <= retries; attempt++ {
		err = e.copyFile(ctx, srcStorage, dstStorage, item, mtime, opts)
		if err == nil {
			return nil
		}
		
		// If context is canceled, do not retry
		if ctx.Err() != nil {
			return err
		}
		
		if attempt < retries {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(1 * time.Second):
			}
		}
	}
	return err
}
