package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/wailsapp/wails/v2/pkg/runtime"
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
	ctx            context.Context
	statePort      port.StatePort
	logPort        port.LogPort
	syncEngine     port.SyncUseCase
	storageFactory port.StorageFactory
}

// NewApp creates a new App application struct
func NewApp(state port.StatePort, logP port.LogPort, e port.SyncUseCase, sf port.StorageFactory) *App {
	return &App{
		statePort:      state,
		logPort:        logP,
		syncEngine:     e,
		storageFactory: sf,
	}
}

// startup is called when the app starts
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	// Restore window size and position if available
	wStr, _ := a.statePort.GetSetting("window.width")
	hStr, _ := a.statePort.GetSetting("window.height")
	xStr, _ := a.statePort.GetSetting("window.x")
	yStr, _ := a.statePort.GetSetting("window.y")

	if w, err := strconv.Atoi(wStr); err == nil {
		if h, err := strconv.Atoi(hStr); err == nil {
			runtime.WindowSetSize(ctx, w, h)
		}
	}
	if x, err := strconv.Atoi(xStr); err == nil {
		if y, err := strconv.Atoi(yStr); err == nil {
			// Workaround: Linux/GTK window managers misinterpret WindowSetPosition,
			// causing window drift. We skip restoring position on Linux to let the WM handle it.
			if runtime.Environment(ctx).Platform != "linux" {
				runtime.WindowSetPosition(ctx, x, y)
			}
		}
	}
}

// beforeClose is called when the application is about to quit.
// We use this to save the window size and position.
func (a *App) beforeClose(ctx context.Context) bool {
	// Save window size and position
	w, h := runtime.WindowGetSize(ctx)
	x, y := runtime.WindowGetPosition(ctx)

	_ = a.statePort.SetSetting("window.width", strconv.Itoa(w))
	_ = a.statePort.SetSetting("window.height", strconv.Itoa(h))
	_ = a.statePort.SetSetting("window.x", strconv.Itoa(x))
	_ = a.statePort.SetSetting("window.y", strconv.Itoa(y))

	return false // returning false means "allow close"
}

type CatalogDTO struct {
	ID              int64  `json:"id"`
	Name            string `json:"name"`
	Description     string `json:"description"`
	SyncMode        string          `json:"sync_mode"`
	CaseSensitivity string          `json:"case_sensitivity"`
	Filters         []FilterRuleDTO `json:"filters"`
}

type MappingDTO struct {
	ID                 int64           `json:"id"`
	CatalogID          int64           `json:"catalog_id"`
	Name               string          `json:"name"`
	SourceType         string          `json:"source_type"`
	SourcePath         string          `json:"source_path"`
	DestinationType    string          `json:"destination_type"`
	DestinationPath    string          `json:"destination_path"`
	ComparisonStrategy string          `json:"comparison_strategy"`
	Filters            []FilterRuleDTO `json:"filters"`
}

type FilterRuleDTO struct {
	Mode    string `json:"mode"`
	Kind    string `json:"kind"`
	Pattern string `json:"pattern"`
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
func (a *App) ListCatalogs() ([]CatalogDTO, error) {
	catalogs, err := a.statePort.ListCatalogs()
	if err != nil {
		return nil, fmt.Errorf("failed to list catalogs: %v", err)
	}

	dtos := make([]CatalogDTO, 0, len(catalogs))
	for _, c := range catalogs {
		dbFilters, err := a.statePort.GetFiltersForCatalog(c.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get catalog filters: %v", err)
		}

		filterDTOs := make([]FilterRuleDTO, 0, len(dbFilters))
		for _, f := range dbFilters {
			filterDTOs = append(filterDTOs, FilterRuleDTO{
				Mode:    f.Mode,
				Kind:    f.Kind,
				Pattern: f.Pattern,
			})
		}

		dtos = append(dtos, CatalogDTO{
			ID:              c.ID,
			Name:            c.Name,
			Description:     c.Description,
			SyncMode:        c.SyncMode,
			CaseSensitivity: c.CaseSensitivity,
			Filters:         filterDTOs,
		})
	}
	return dtos, nil
}

// SaveCatalog creates or updates a catalog.
func (a *App) SaveCatalog(dto CatalogDTO) (CatalogDTO, error) {
	c := port.Catalog{
		ID:              dto.ID,
		Name:            dto.Name,
		Description:     dto.Description,
		SyncMode:        dto.SyncMode,
		CaseSensitivity: dto.CaseSensitivity,
	}

	if c.ID == 0 {
		id, err := a.statePort.CreateCatalog(c)
		if err != nil {
			return dto, fmt.Errorf("failed to create catalog: %v", err)
		}
		dto.ID = id
		c.ID = id
	} else {
		if err := a.statePort.UpdateCatalog(c); err != nil {
			return dto, fmt.Errorf("failed to update catalog: %v", err)
		}
	}

	// Save filters
	filterRules := make([]port.FilterRule, 0, len(dto.Filters))
	for _, f := range dto.Filters {
		filterRules = append(filterRules, port.FilterRule{
			CatalogID: &c.ID,
			Mode:      f.Mode,
			Pattern:   f.Pattern,
			Kind:      f.Kind,
		})
	}
	if err := a.statePort.SaveFiltersForCatalog(c.ID, filterRules); err != nil {
		return dto, fmt.Errorf("failed to save catalog filters: %v", err)
	}

	return dto, nil
}

// DeleteCatalog deletes a catalog and all its mappings.
func (a *App) DeleteCatalog(id int64) error {
	return a.statePort.DeleteCatalog(id)
}

// GetMappings returns the mappings for a given catalog.
func (a *App) GetMappings(catalogID int64) ([]MappingDTO, error) {
	mappings, err := a.statePort.GetMappingsForCatalog(catalogID)
	if err != nil {
		return nil, fmt.Errorf("failed to get mappings: %v", err)
	}

	dtos := make([]MappingDTO, 0, len(mappings))
	for _, m := range mappings {
		// Load filters
		dbFilters, err := a.statePort.GetFiltersForMapping(m.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get filters for mapping %d: %v", m.ID, err)
		}
		
		var filterDTOs []FilterRuleDTO
		for _, f := range dbFilters {
			filterDTOs = append(filterDTOs, FilterRuleDTO{
				Mode:    f.Mode,
				Kind:    f.Kind,
				Pattern: f.Pattern,
			})
		}

		dtos = append(dtos, MappingDTO{
			ID:                 m.ID,
			CatalogID:          m.CatalogID,
			Name:               m.Name,
			SourceType:         string(m.SourceType),
			SourcePath:         m.SourcePath,
			DestinationType:    string(m.DestinationType),
			DestinationPath:    m.DestinationPath,
			ComparisonStrategy: m.ComparisonStrategy,
			Filters:            filterDTOs,
		})
	}
	
	dtosBytes, _ := json.Marshal(dtos)
	debugLog(fmt.Sprintf("GetMappings END - Returning JSON: %s\n", string(dtosBytes)))
	
	return dtos, nil
}

// debugLog appends a string to debug.log
func debugLog(msg string) {
	f, err := os.OpenFile("debug.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err == nil {
		f.WriteString(msg)
		f.Close()
	}
}

// SaveMapping creates or updates a mapping.
func (a *App) SaveMapping(dto MappingDTO) (MappingDTO, error) {
	debugLog(fmt.Sprintf("SaveMapping START - DTO: %+v\n", dto))
	fmt.Printf("SaveMapping called with ID=%d, Filters count=%d\n", dto.ID, len(dto.Filters))
	m := port.Mapping{
		ID:                 dto.ID,
		CatalogID:          dto.CatalogID,
		Name:               dto.Name,
		SourceType:         dto.SourceType,
		SourcePath:         dto.SourcePath,
		DestinationType:    dto.DestinationType,
		DestinationPath:    dto.DestinationPath,
		ComparisonStrategy: dto.ComparisonStrategy,
	}

	if m.ID == 0 {
		id, err := a.statePort.CreateMapping(m)
		if err != nil {
			debugLog(fmt.Sprintf("CreateMapping error: %v\n", err))
			return dto, fmt.Errorf("failed to create mapping: %v", err)
		}
		dto.ID = id
	} else {
		if err := a.statePort.UpdateMapping(m); err != nil {
			debugLog(fmt.Sprintf("UpdateMapping error: %v\n", err))
			return dto, fmt.Errorf("failed to update mapping: %v", err)
		}
	}

	// Save filters
	var rules []port.FilterRule
	for _, f := range dto.Filters {
		mappingID := dto.ID
		rules = append(rules, port.FilterRule{
			MappingID: &mappingID,
			Mode:      f.Mode,
			Kind:      f.Kind,
			Pattern:   f.Pattern,
		})
	}
	
	debugLog(fmt.Sprintf("Saving %d filters for mapping %d\n", len(rules), dto.ID))

	if err := a.statePort.SaveFiltersForMapping(dto.ID, rules); err != nil {
		debugLog(fmt.Sprintf("SaveFiltersForMapping error: %v\n", err))
		return dto, fmt.Errorf("failed to save filters: %v", err)
	}

	debugLog(fmt.Sprintf("SaveMapping END - Success ID: %d\n", dto.ID))
	return dto, nil
}

// DeleteMapping deletes a mapping.
func (a *App) DeleteMapping(id int64) error {
	return a.statePort.DeleteMapping(id)
}

// RunScan runs a dry run scan to generate a preview. session by scanning the mapping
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

	source, err := a.storageFactory.CreateAdapter(mapping.SourceType)
	if err != nil {
		return "", fmt.Errorf("failed to create source adapter: %v", err)
	}
	
	dest, err := a.storageFactory.CreateAdapter(mapping.DestinationType)
	if err != nil {
		return "", fmt.Errorf("failed to create dest adapter: %v", err)
	}

	catalogFilters, _ := a.statePort.GetFiltersForCatalog(catalogID)
	mappingFilters, _ := a.statePort.GetFiltersForMapping(mapping.ID)
	
	allFilters := append(catalogFilters, mappingFilters...)

	items, err := a.syncEngine.Scan(a.ctx, source, dest, mapping, allFilters)
	if err != nil {
		return "", fmt.Errorf("scan failed: %v", err)
	}

	sessionID := uuid.New().String()
	
	for i := range items {
		items[i].PreviewID = sessionID
	}
	
	if err := a.statePort.SavePreviewItems(items); err != nil {
		return "", fmt.Errorf("failed to save preview items: %v", err)
	}

	return sessionID, nil
}

// SelectDirectory opens a native OS folder picker dialog and returns the selected path.
// It returns an empty string if the user cancels.
func (a *App) SelectDirectory() (string, error) {
	opts := runtime.OpenDialogOptions{
		Title: "Select Folder",
	}
	path, err := runtime.OpenDirectoryDialog(a.ctx, opts)
	if err != nil {
		return "", fmt.Errorf("failed to open directory dialog: %v", err)
	}
	return path, nil
}

// GetSetting retrieves an application setting from the database.
func (a *App) GetSetting(key string) (string, error) {
	return a.statePort.GetSetting(key)
}

// SetSetting saves an application setting to the database.
func (a *App) SetSetting(key, value string) error {
	return a.statePort.SetSetting(key, value)
}

// GetScanResults returns the result of a preview session.
func (a *App) GetScanResults(previewID string) ([]PreviewItemDTO, error) {
	items, err := a.statePort.GetPreviewItems(previewID, 0, 1000)
	if err != nil {
		return nil, fmt.Errorf("failed to get preview items: %v", err)
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("preview session not found or expired")
	}

	dtos := make([]PreviewItemDTO, 0, len(items))
	for i, item := range items {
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
	items, err := a.statePort.GetPreviewItems(previewID, 0, 1000)
	if err != nil || len(items) == 0 {
		return "", fmt.Errorf("preview session not found or empty")
	}
	
	mappingID := items[0].MappingID
	
	mapping, err := a.statePort.GetMapping(mappingID)
	if err != nil {
		return "", fmt.Errorf("failed to resolve catalog id from mapping: %v", err)
	}
	
	// Create a SyncLog entry
	now := time.Now()
	syncLog := port.SyncLog{
		CatalogID: mapping.CatalogID,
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
			MappingID: mappingID,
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

	opts := port.ExecuteOptions{
		DryRun:     dryRun,
		OnProgress: progressCallback,
	}

	// We need source and dest adapters
	source, _ := a.storageFactory.CreateAdapter("local")
	dest, _ := a.storageFactory.CreateAdapter("local")

	execErr := a.syncEngine.Execute(a.ctx, source, dest, items, opts)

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

	// Clean up session from DB
	_ = a.statePort.DeletePreview(previewID)

	if dryRun {
		return "Dry run simulation completed successfully", nil
	}
	return "Sync completed successfully", nil
}
