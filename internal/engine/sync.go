package engine

import (
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"sort"
	"strconv"
	"sync"
	"sync/atomic"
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

type progressReader struct {
	ctx            context.Context
	r              io.Reader
	side           string
	path           string
	totalBytes     int64
	bytesProcessed int64
	onProgress     func(side string, path string, bytesProcessed int64, totalBytes int64)
	lastUpdate     time.Time
}

func (pr *progressReader) Read(p []byte) (int, error) {
	select {
	case <-pr.ctx.Done():
		return 0, pr.ctx.Err()
	default:
	}

	n, err := pr.r.Read(p)
	if n > 0 {
		pr.bytesProcessed += int64(n)
		if pr.onProgress != nil {
			if pr.bytesProcessed == pr.totalBytes || time.Since(pr.lastUpdate) > 100*time.Millisecond {
				pr.onProgress(pr.side, pr.path, pr.bytesProcessed, pr.totalBytes)
				pr.lastUpdate = time.Now()
			}
		}
	}
	return n, err
}

func (e *SyncEngine) computeHash(ctx context.Context, storage port.StoragePort, side string, path string, algo string, size int64, onProgress func(string, string, int64, int64)) (string, error) {
	if algo == "" {
		return "", nil
	}
	rc, err := storage.OpenReader(ctx, path)
	if err != nil {
		return "", err
	}
	defer func() { _ = rc.Close() }()

	var h hash.Hash
	switch algo {
	case "sha256":
		h = sha256.New()
	case "md5":
		h = md5.New()
	default:
		return "", fmt.Errorf("unsupported hash algorithm for computation: %s", algo)
	}

	pr := &progressReader{
		ctx:            ctx,
		r:              rc,
		side:           side,
		path:           path,
		totalBytes:     size,
		bytesProcessed: 0,
		onProgress:     onProgress,
		lastUpdate:     time.Now(),
	}

	if _, err := io.Copy(h, pr); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Scan compares the source and destination storage and returns a list of PreviewItems
func (e *SyncEngine) Scan(ctx context.Context, source port.StoragePort, dest port.StoragePort, mapping port.Mapping, filters []port.FilterRule, syncMode string, opts port.ScanOptions) ([]port.PreviewItem, error) {
	caseSensitivity := opts.CaseSensitivity
	matcher := NewFilterMatcher(filters, caseSensitivity)

	srcCh, srcErrs := source.Walk(ctx, matcher.ShouldDescend)
	dstCh, dstErrs := dest.Walk(ctx, matcher.ShouldDescend)
	
	srcFiles := make(map[string]port.Entry)
	dstFiles := make(map[string]port.Entry)
	
	srcCount := 0
	dstCount := 0
	lastUpdate := time.Now()

	var totalComparisons int
	var srcCompleted int32
	var dstCompleted int32

	var progressMu sync.Mutex
	notifyProgress := func(phase string, force bool) {
		progressMu.Lock()
		defer progressMu.Unlock()
		if opts.OnProgress != nil {
			if force || time.Since(lastUpdate) > 100*time.Millisecond {
				opts.OnProgress(srcCount, dstCount, phase, totalComparisons, int(atomic.LoadInt32(&srcCompleted)), int(atomic.LoadInt32(&dstCompleted)))
				lastUpdate = time.Now()
			}
		}
	}

	for srcCh != nil || srcErrs != nil || dstCh != nil || dstErrs != nil {
		select {
		case err, ok := <-srcErrs:
			if !ok {
				srcErrs = nil
			} else if err != nil {
				return nil, err
			}
		case entry, ok := <-srcCh:
			if !ok {
				srcCh = nil
			} else {
				srcFiles[entry.RelativePath] = entry
				srcCount++
				notifyProgress("scanning", false)
			}
		case err, ok := <-dstErrs:
			if !ok {
				dstErrs = nil
			} else if err != nil {
				return nil, err
			}
		case entry, ok := <-dstCh:
			if !ok {
				dstCh = nil
			} else {
				dstFiles[entry.RelativePath] = entry
				dstCount++
				notifyProgress("scanning", false)
			}
		}
	}
	notifyProgress("comparing", true)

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

	isChanged := func(current port.Entry, state *port.FileState, storage port.StoragePort, side string) bool {
		cap := storage.Capabilities()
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
			hashStr := current.Hash
			if hashStr == "" && cap.ContentHash {
				computed, err := e.computeHash(ctx, storage, side, current.RelativePath, cap.HashAlgorithm, current.Size, opts.OnHashing)
				if err == nil {
					hashStr = computed
				}
			}
			if hashStr != "" && state.Checksum != nil && *state.Checksum != "" {
				return hashStr != *state.Checksum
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

	allKeys := make([]string, 0, len(allPaths))
	for p := range allPaths {
		if matcher.ShouldInclude(p) {
			allKeys = append(allKeys, p)
		}
	}
	totalComparisons = len(allKeys)
	sort.Strings(allKeys)

	srcResults := make(map[string]bool)
	dstResults := make(map[string]bool)
	var srcErr, dstErr error

	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		for _, path := range allKeys {
			select {
			case <-ctx.Done():
				srcErr = ctx.Err()
				return
			default:
			}
			
			srcEntry, srcExists := srcFiles[path]
			var srcState *port.FileState
			if pair := knownStates[path]; pair != nil {
				srcState = pair.source
			}
			
			if srcExists {
				srcResults[path] = isChanged(srcEntry, srcState, source, "source")
				atomic.AddInt32(&srcCompleted, 1)
				notifyProgress("comparing", false)
			} else if srcState != nil {
				srcResults[path] = true
			}
		}
	}()

	go func() {
		defer wg.Done()
		for _, path := range allKeys {
			select {
			case <-ctx.Done():
				dstErr = ctx.Err()
				return
			default:
			}
			
			dstEntry, dstExists := dstFiles[path]
			var dstState *port.FileState
			if pair := knownStates[path]; pair != nil {
				dstState = pair.dest
			}
			
			if dstExists {
				dstResults[path] = isChanged(dstEntry, dstState, dest, "dest")
				atomic.AddInt32(&dstCompleted, 1)
				notifyProgress("comparing", false)
			} else if dstState != nil {
				dstResults[path] = true
			}
		}
	}()

	wg.Wait()
	if srcErr != nil {
		return nil, srcErr
	}
	if dstErr != nil {
		return nil, dstErr
	}

	for _, path := range allKeys {
		srcEntry, srcExists := srcFiles[path]
		dstEntry, dstExists := dstFiles[path]
		srcChanged := srcResults[path]
		dstChanged := dstResults[path]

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
				} else if mapping.ComparisonStrategy == "size_only" {
					different = false
				} else if mapping.ComparisonStrategy == "checksum" {
					srcHash := srcEntry.Hash
					dstHash := dstEntry.Hash
					srcAlgo := source.Capabilities().HashAlgorithm
					dstAlgo := dest.Capabilities().HashAlgorithm
					
					var wg2 sync.WaitGroup
					if srcHash == "" && srcAlgo != "" {
						wg2.Add(1)
						go func() {
							defer wg2.Done()
							computed, err := e.computeHash(ctx, source, "source", srcEntry.RelativePath, srcAlgo, srcEntry.Size, opts.OnHashing)
							if err == nil {
								srcHash = computed
							}
						}()
					}
					if dstHash == "" && dstAlgo != "" {
						wg2.Add(1)
						go func() {
							defer wg2.Done()
							computed, err := e.computeHash(ctx, dest, "dest", dstEntry.RelativePath, dstAlgo, dstEntry.Size, opts.OnHashing)
							if err == nil {
								dstHash = computed
							}
						}()
					}
					wg2.Wait()

					if srcAlgo != dstAlgo {
						if source.Capabilities().HashAlgorithm == "sha256" && dstAlgo != "" {
							computed, err := e.computeHash(ctx, source, "source", srcEntry.RelativePath, dstAlgo, srcEntry.Size, opts.OnHashing)
							if err == nil {
								srcHash = computed
								srcAlgo = dstAlgo
							}
						} else if dest.Capabilities().HashAlgorithm == "sha256" && srcAlgo != "" {
							computed, err := e.computeHash(ctx, dest, "dest", dstEntry.RelativePath, srcAlgo, dstEntry.Size, opts.OnHashing)
							if err == nil {
								dstHash = computed
								dstAlgo = srcAlgo
							}
						}
					}

					if srcHash != "" && dstHash != "" && srcAlgo == dstAlgo {
						different = (srcHash != dstHash)
					} else {
						diff := srcEntry.LastModified.Sub(dstEntry.LastModified).Seconds()
						if diff < -2.0 || diff > 2.0 {
							different = true
						}
					}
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
					different := false
					if srcEntry.Size != dstEntry.Size {
						different = true
					} else if mapping.ComparisonStrategy == "checksum" {
						srcHash := srcEntry.Hash
						dstHash := dstEntry.Hash
						srcAlgo := source.Capabilities().HashAlgorithm
						dstAlgo := dest.Capabilities().HashAlgorithm
						
						var wg2 sync.WaitGroup
						if srcHash == "" && srcAlgo != "" {
							wg2.Add(1)
							go func() {
								defer wg2.Done()
								computed, err := e.computeHash(ctx, source, "source", srcEntry.RelativePath, srcAlgo, srcEntry.Size, opts.OnHashing)
								if err == nil {
									srcHash = computed
								}
							}()
						}
						if dstHash == "" && dstAlgo != "" {
							wg2.Add(1)
							go func() {
								defer wg2.Done()
								computed, err := e.computeHash(ctx, dest, "dest", dstEntry.RelativePath, dstAlgo, dstEntry.Size, opts.OnHashing)
								if err == nil {
									dstHash = computed
								}
							}()
						}
						wg2.Wait()

						if srcAlgo != dstAlgo {
							if source.Capabilities().HashAlgorithm == "sha256" && dstAlgo != "" {
								computed, err := e.computeHash(ctx, source, "source", srcEntry.RelativePath, dstAlgo, srcEntry.Size, opts.OnHashing)
								if err == nil {
									srcHash = computed
									srcAlgo = dstAlgo
								}
							} else if dest.Capabilities().HashAlgorithm == "sha256" && srcAlgo != "" {
								computed, err := e.computeHash(ctx, dest, "dest", dstEntry.RelativePath, srcAlgo, dstEntry.Size, opts.OnHashing)
								if err == nil {
									dstHash = computed
									dstAlgo = srcAlgo
								}
							}
						}

						if srcHash != "" && dstHash != "" && srcAlgo == dstAlgo {
							different = (srcHash != dstHash)
						} else {
							diff := srcEntry.LastModified.Sub(dstEntry.LastModified).Seconds()
							if diff < -2.0 || diff > 2.0 {
								different = true
							}
						}
					} else if mapping.ComparisonStrategy == "size_and_date" {
						diff := srcEntry.LastModified.Sub(dstEntry.LastModified).Seconds()
						if diff < -2.0 || diff > 2.0 {
							different = true
						}
					}
					
					if different {
						item.ProposedAction = "conflict"
						item.Status = "conflict"
					} else {
						// They are identical on disk! We just need to update the database state
						item.ProposedAction = "update_state"
						item.Status = "unchanged"
					}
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

	notifyProgress("comparing", true)
	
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

	var matcher *FilterMatcher
	if len(opts.Filters) > 0 {
		caseSensitivity := opts.CaseSensitivity
		matcher = NewFilterMatcher(opts.Filters, caseSensitivity)
	}

	var batchFileStates []port.FileState
	
	saveBatch := func() {
		if len(batchFileStates) > 0 {
			_ = e.statePort.SaveFileStates(batchFileStates)
			batchFileStates = nil
		}
	}
	defer saveBatch()

	for _, item := range items {
		// Check context cancellation
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		if item.ChosenAction == "skip" {
			continue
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
		var computedHash string

		// Delete Scoping Safety Guard: 
		// If the item is scheduled for deletion, ensure it is NOT excluded by current filters!
		if (item.ChosenAction == "delete_dest" || item.ChosenAction == "delete_source") && matcher != nil {
			if !matcher.ShouldInclude(item.RelativePath) {
				if opts.OnProgress != nil {
					opts.OnProgress(item, fmt.Errorf("safety guard: file excluded by filter, skipping delete"))
				}
				continue
			}
		}

		switch item.ChosenAction {
		case "copy_to_dest":
			algo := dest.Capabilities().HashAlgorithm
			if algo == "" {
				algo = source.Capabilities().HashAlgorithm
			}
			computedHash, opErr = e.copyWithRetry(ctx, source, dest, item, item.SourceModified, algo, retryCount, opts)
		case "delete_dest":
			opErr = dest.DeleteFile(ctx, item.RelativePath)
		case "copy_to_source":
			algo := source.Capabilities().HashAlgorithm
			if algo == "" {
				algo = dest.Capabilities().HashAlgorithm
			}
			computedHash, opErr = e.copyWithRetry(ctx, dest, source, item, item.DestinationModified, algo, retryCount, opts)
		case "delete_source":
			opErr = source.DeleteFile(ctx, item.RelativePath)
		case "skip", "conflict", "update_state":
			// Do nothing
		}
		
		if opts.OnProgress != nil {
			opts.OnProgress(item, opErr)
		}
		
		if opErr != nil {
			return opErr
		}

		switch item.ChosenAction {
		case "update_state":
			now := time.Now()
			srcTime := now
			if item.SourceModified != nil {
				srcTime = *item.SourceModified
			}
			dstTime := now
			if item.DestinationModified != nil {
				dstTime = *item.DestinationModified
			}
			
			batchFileStates = append(batchFileStates, port.FileState{
				MappingID:    item.MappingID,
				Side:         "source",
				RelativePath: item.RelativePath,
				SizeBytes:    item.SourceSizeBytes,
				LastModified: srcTime,
				SyncedAt:     now,
			}, port.FileState{
				MappingID:    item.MappingID,
				Side:         "dest",
				RelativePath: item.RelativePath,
				SizeBytes:    item.DestinationSizeBytes,
				LastModified: dstTime,
				SyncedAt:     now,
			})
		case "copy_to_dest", "copy_to_source":
			srcStat, err1 := source.Stat(ctx, item.RelativePath)
			dstStat, err2 := dest.Stat(ctx, item.RelativePath)
			if err1 == nil && err2 == nil {
				now := time.Now()
				
				// Use the on-the-fly computed hash if we just performed a copy
				if computedHash != "" {
					if srcStat.Hash == "" {
						srcStat.Hash = computedHash
					}
					if dstStat.Hash == "" {
						dstStat.Hash = computedHash
					}
				}
				var srcHashPtr, dstHashPtr *string
				if srcStat.Hash != "" {
					srcHashPtr = &srcStat.Hash
				}
				if dstStat.Hash != "" {
					dstHashPtr = &dstStat.Hash
				}
				batchFileStates = append(batchFileStates, port.FileState{
					MappingID:    item.MappingID,
					Side:         "source",
					RelativePath: item.RelativePath,
					SizeBytes:    srcStat.Size,
					LastModified: srcStat.LastModified,
					Checksum:     srcHashPtr,
					SyncedAt:     now,
				}, port.FileState{
					MappingID:    item.MappingID,
					Side:         "dest",
					RelativePath: item.RelativePath,
					SizeBytes:    dstStat.Size,
					LastModified: dstStat.LastModified,
					Checksum:     dstHashPtr,
					SyncedAt:     now,
				})
			}
		case "delete_dest", "delete_source":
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

func (e *SyncEngine) copyFile(ctx context.Context, srcStorage port.StoragePort, dstStorage port.StoragePort, item port.PreviewItem, mtime *time.Time, algo string, opts port.ExecuteOptions) (string, error) {
	reader, err := srcStorage.OpenReader(ctx, item.RelativePath)
	if err != nil {
		return "", err
	}
	defer func() { _ = reader.Close() }()
	
	writer, err := dstStorage.OpenWriter(ctx, item.RelativePath)
	if err != nil {
		return "", err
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
	
	var hasher hash.Hash
	if algo == "md5" {
		hasher = md5.New()
	} else {
		hasher = sha256.New()
	}
	
	// TeeReader duplicates reads: it sends bytes to BOTH the hasher and the progress writer
	hashReader := io.TeeReader(reader, hasher)
	progressReader := io.TeeReader(hashReader, pw)

	// Context-aware copy loop
	buf := make([]byte, 32*1024)
	for {
		select {
		case <-ctx.Done():
			abortWriter()
			return "", ctx.Err()
		default:
		}
		
		n, err := progressReader.Read(buf)
		if n > 0 {
			_, wErr := writer.Write(buf[:n])
			if wErr != nil {
				abortWriter()
				return "", wErr
			}
		}
		if err != nil {
			if err == io.EOF {
				wErr := writer.Close() // Successful finish
				if wErr == nil && mtime != nil {
					_ = dstStorage.SetModTime(ctx, item.RelativePath, *mtime)
				}
				return fmt.Sprintf("%x", hasher.Sum(nil)), wErr
			}
			abortWriter()
			return "", err
		}
	}
}

func (e *SyncEngine) copyWithRetry(ctx context.Context, srcStorage port.StoragePort, dstStorage port.StoragePort, item port.PreviewItem, mtime *time.Time, algo string, retries int, opts port.ExecuteOptions) (string, error) {
	var err error
	var computedHash string
	for attempt := 0; attempt <= retries; attempt++ {
		computedHash, err = e.copyFile(ctx, srcStorage, dstStorage, item, mtime, algo, opts)
		if err == nil {
			return computedHash, nil
		}
		
		// If context is canceled, do not retry
		if ctx.Err() != nil {
			return "", err
		}
		
		if attempt < retries {
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-time.After(1 * time.Second):
			}
		}
	}
	return "", err
}
