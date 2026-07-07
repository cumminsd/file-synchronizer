package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"synchronizer/internal/adapter/storage"
	"synchronizer/internal/engine"
	"synchronizer/internal/port"
)

// previewSession holds the memory state for an active scan
type previewSession struct {
	CatalogID int64
	Mapping   port.Mapping
	Items     []port.PreviewItem
	Source    port.StoragePort
	Dest      port.StoragePort
}

// App struct
type App struct {
	ctx        context.Context
	statePort  port.StatePort
	logPort    port.LogPort
	syncEngine *engine.SyncEngine
	previews   map[string]*previewSession
}

// NewApp creates a new App application struct
func NewApp(state port.StatePort, logP port.LogPort, e *engine.SyncEngine) *App {
	return &App{
		statePort:  state,
		logPort:    logP,
		syncEngine: e,
		previews:   make(map[string]*previewSession),
	}
}

// startup is called when the app starts
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

type CatalogDTO struct {
	ID              int64  `json:"id"`
	Name            string `json:"name"`
	Description     string `json:"description"`
	SyncMode        string `json:"sync_mode"`
	CaseSensitivity string `json:"case_sensitivity"`
}

type MappingDTO struct {
	ID                 int64  `json:"id"`
	SourcePath         string `json:"source_path"`
	DestinationPath    string `json:"destination_path"`
	ComparisonStrategy string `json:"comparison_strategy"`
}

type PreviewItemDTO struct {
	ID             int64  `json:"id"`
	RelativePath   string `json:"relative_path"`
	Status         string `json:"status"`
	ProposedAction string `json:"proposed_action"`
	ChosenAction   string `json:"chosen_action"`
	SizeBytes      int64  `json:"size_bytes"`
}

// ListCatalogs returns catalogs from the SQLite database
func (a *App) ListCatalogs() []CatalogDTO {
	catalogs, err := a.statePort.ListCatalogs()
	if err != nil {
		return []CatalogDTO{}
	}

	dtos := make([]CatalogDTO, 0, len(catalogs))
	for _, c := range catalogs {
		dtos = append(dtos, CatalogDTO{
			ID:              c.ID,
			Name:            c.Name,
			Description:     c.Description,
			SyncMode:        c.SyncMode,
			CaseSensitivity: c.CaseSensitivity,
		})
	}
	return dtos
}

// GetMappings returns mappings for a catalog from the SQLite database
func (a *App) GetMappings(catalogID int64) []MappingDTO {
	mappings, err := a.statePort.GetMappingsForCatalog(catalogID)
	if err != nil {
		return []MappingDTO{}
	}

	dtos := make([]MappingDTO, 0, len(mappings))
	for _, m := range mappings {
		dtos = append(dtos, MappingDTO{
			ID:                 m.ID,
			SourcePath:         m.SourcePath,
			DestinationPath:    m.DestinationPath,
			ComparisonStrategy: m.ComparisonStrategy,
		})
	}
	return dtos
}

// RunScan creates a new preview session by scanning the mapping
func (a *App) RunScan(catalogID int64) (string, error) {
	mappings, err := a.statePort.GetMappingsForCatalog(catalogID)
	if err != nil {
		return "", fmt.Errorf("failed to get mappings: %v", err)
	}

	if len(mappings) == 0 {
		return "", fmt.Errorf("no mappings found for catalog %d", catalogID)
	}
	
	// For MVP, we just process the first mapping
	mapping := mappings[0]

	// In the future, use a Factory based on SourceType/DestinationType
	source := storage.NewLocalDiskAdapter()
	dest := storage.NewLocalDiskAdapter()

	items, err := a.syncEngine.Scan(a.ctx, source, dest, mapping)
	if err != nil {
		return "", fmt.Errorf("scan failed: %v", err)
	}

	sessionID := uuid.New().String()
	a.previews[sessionID] = &previewSession{
		CatalogID: catalogID,
		Mapping:   mapping,
		Items:     items,
		Source:    source,
		Dest:      dest,
	}

	return sessionID, nil
}

// GetScanResults returns the items for a given preview session
func (a *App) GetScanResults(previewID string) ([]PreviewItemDTO, error) {
	session, ok := a.previews[previewID]
	if !ok {
		return nil, fmt.Errorf("preview session not found or expired")
	}

	dtos := make([]PreviewItemDTO, 0, len(session.Items))
	for i, item := range session.Items {
		dtos = append(dtos, PreviewItemDTO{
			ID:             int64(i + 1),
			RelativePath:   item.RelativePath,
			Status:         item.Status,
			ProposedAction: item.ProposedAction,
			ChosenAction:   item.ChosenAction,
			SizeBytes:      item.SizeBytes,
		})
	}
	return dtos, nil
}

// Sync executes the sync plan
func (a *App) Sync(previewID string, dryRun bool) (string, error) {
	session, ok := a.previews[previewID]
	if !ok {
		return "", fmt.Errorf("preview session not found or expired")
	}

	// Create a SyncLog entry
	now := time.Now()
	syncLog := port.SyncLog{
		CatalogID: session.CatalogID,
		StartedAt: now,
		Status:    "running",
	}
	
	logID, err := a.logPort.CreateSyncLog(syncLog)
	if err != nil {
		return "", fmt.Errorf("failed to create sync log: %v", err)
	}

	filesCopied := 0
	filesDeleted := 0

	progressCallback := func(item port.PreviewItem, execErr error) {
		// Log each item as it is processed
		detail := "success"
		if execErr != nil {
			detail = execErr.Error()
		}
		
		entry := port.SyncLogEntry{
			SyncLogID: logID,
			MappingID: session.Mapping.ID,
			Timestamp: time.Now(),
			Action:    item.ChosenAction,
			FilePath:  item.RelativePath,
			Detail:    detail,
		}
		
		if dryRun {
			entry.Detail = "(DRY RUN) " + entry.Detail
		}
		
		_ = a.logPort.WriteLogEntry(entry)
		
		if execErr == nil {
			if item.ChosenAction == "copy_to_dest" || item.ChosenAction == "copy_to_source" {
				filesCopied++
			} else if item.ChosenAction == "delete_dest" || item.ChosenAction == "delete_source" {
				filesDeleted++
			}
		}
		
		// TODO: emit Wails event to frontend so UI can show progress
	}

	opts := engine.ExecuteOptions{
		DryRun:     dryRun,
		OnProgress: progressCallback,
	}

	execErr := a.syncEngine.Execute(a.ctx, session.Source, session.Dest, session.Items, opts)

	// Finalize SyncLog
	finishedAt := time.Now()
	syncLog.ID = logID
	syncLog.FinishedAt = &finishedAt
	syncLog.FilesCopied = filesCopied
	syncLog.FilesDeleted = filesDeleted
	
	if execErr != nil {
		syncLog.Status = "error"
		syncLog.ErrorMessage = execErr.Error()
	} else {
		syncLog.Status = "success"
	}
	
	_ = a.logPort.UpdateSyncLog(syncLog)

	if execErr != nil {
		return "", fmt.Errorf("sync execution failed: %v", execErr)
	}

	// Clean up session cache to save memory
	delete(a.previews, previewID)

	if dryRun {
		return "Dry run simulation completed successfully", nil
	}
	return "Sync completed successfully", nil
}
