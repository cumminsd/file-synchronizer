package main

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"synchronizer/internal/port"

	"github.com/google/uuid"
	"github.com/wailsapp/wails/v3/pkg/application"
	"synchronizer/internal/update"
)

// previewSession holds the memory state for an active scan


// App struct
type App struct {
	ctx            context.Context
	wailsApp       *application.App
	mainWindow     *application.WebviewWindow
	statePort      port.StatePort
	logPort        port.LogPort
	syncEngine     port.SyncUseCase
	storageFactory port.StorageFactory
	syncCancel     context.CancelFunc
	syncMu         sync.Mutex
	isTest         bool
	secretStore    port.SecretStore
	version        string
	appDataDir     string
	updater        *update.Updater
	latestRelease  *update.Release
}

func NewApp(state port.StatePort, logP port.LogPort, e port.SyncUseCase, sf port.StorageFactory, sec port.SecretStore, version string, appDataDir string) *App {
	up, _ := update.NewUpdater() // Ignore error for now, it's just a config fail
	return &App{
		ctx:            context.Background(),
		statePort:      state,
		logPort:        logP,
		syncEngine:     e,
		storageFactory: sf,
		secretStore:    sec,
		version:        version,
		appDataDir:     appDataDir,
		updater:        up,
	}
}

// SetWailsApp sets the Wails v3 application instance for dialogs, events, and lifecycle control.
func (a *App) SetWailsApp(wailsApp *application.App) {
	a.wailsApp = wailsApp
}

// SetWindow sets the primary WebviewWindow instance.
func (a *App) SetWindow(window *application.WebviewWindow) {
	a.mainWindow = window
}

func (a *App) emitEvent(name string, data any) {
	if !a.isTest && a.wailsApp != nil {
		a.wailsApp.Event.Emit(name, data)
	}
}

// GetVersion returns the current application version
func (a *App) GetVersion() string {
	return a.version
}

// CancelSync aborts an ongoing sync operation
func (a *App) CancelSync() {
	a.syncMu.Lock()
	defer a.syncMu.Unlock()
	if a.syncCancel != nil {
		a.syncCancel()
	}
}

// ServiceStartup is called by Wails v3 when the application starts.
func (a *App) ServiceStartup(ctx context.Context, _ application.ServiceOptions) error {
	a.ctx = ctx

	// Trigger update check in background, but only for release builds and not when running tests
	if flag.Lookup("test.v") == nil && !update.IsDevVersion(a.version) {
		go func() {
			log.Println("Auto-Updater: Checking for updates...")
			info, err := a.CheckForUpdate()
			if err != nil {
				log.Printf("Auto-Updater: Error checking for updates: %v", err)
				return
			}
			log.Printf("Auto-Updater: Update check complete. Available=%v, Version=%s", info.Available, info.Version)
			if info.Available {
				a.emitEvent("update-available", info)
			}
		}()
	}

	return nil
}

// saveWindowState persists the window size and position before closing.
func (a *App) saveWindowState() {
	if a.mainWindow == nil {
		return
	}
	w, h := a.mainWindow.Size()
	x, y := a.mainWindow.Position()

	if w >= 640 && h >= 480 {
		_ = a.statePort.SetSetting("window.width", strconv.Itoa(w))
		_ = a.statePort.SetSetting("window.height", strconv.Itoa(h))
	}
	_ = a.statePort.SetSetting("window.x", strconv.Itoa(x))
	_ = a.statePort.SetSetting("window.y", strconv.Itoa(y))
}

type CatalogDTO struct {
	ID              int64           `json:"id"`
	Name            string          `json:"name"`
	Description     string          `json:"description"`
	SyncMode        string          `json:"sync_mode"`
	CaseSensitivity string          `json:"case_sensitivity"`
	Filters         []FilterRuleDTO `json:"filters"`
}

type MappingDTO struct {
	ID                     int64             `json:"id"`
	CatalogID              int64             `json:"catalog_id"`
	Name                   string            `json:"name"`
	SourceType             string            `json:"source_type"`
	SourcePath             string            `json:"source_path"`
	SourceCredentials      map[string]string `json:"source_credentials,omitempty"`
	DestinationType        string            `json:"destination_type"`
	DestinationPath        string            `json:"destination_path"`
	DestinationCredentials map[string]string `json:"destination_credentials,omitempty"`
	ComparisonStrategy     string            `json:"comparison_strategy"`
	IsActive               bool              `json:"is_active"`
	SortOrder              int               `json:"sort_order"`
	Filters                []FilterRuleDTO   `json:"filters"`
}

type FilterRuleDTO struct {
	Mode    string `json:"mode"`
	Kind    string `json:"kind"`
	Pattern string `json:"pattern"`
}

type PreviewItemDTO struct {
	ID             int64  `json:"id"`
	MappingName    string `json:"mapping_name"`
	RelativePath   string `json:"relative_path"`
	Status         string `json:"status"`
	ProposedAction string `json:"proposed_action"`
	ChosenAction   string `json:"chosen_action"`
	SizeBytes            int64      `json:"size_bytes"`
	SourceSizeBytes      int64      `json:"source_size_bytes"`
	DestinationSizeBytes int64      `json:"destination_size_bytes"`
	SourceModified       *time.Time `json:"source_modified" ts_type:"string"`
	DestinationModified  *time.Time `json:"destination_modified" ts_type:"string"`
	Detail               string     `json:"detail"`
}


type OverlapWarningDTO struct {
	Mapping1Name string `json:"mapping1_name"`
	Mapping2Name string `json:"mapping2_name"`
	Description  string `json:"description"`
}

type SyncLogDTO struct {
	ID              int64      `json:"id"`
	CatalogID       int64      `json:"catalog_id"`
	StartedAt       time.Time  `json:"started_at" ts_type:"string"`
	FinishedAt      *time.Time `json:"finished_at" ts_type:"string"`
	Status          string     `json:"status"`
	FilesCopied     int        `json:"files_copied"`
	FilesDeleted    int        `json:"files_deleted"`
	FilesIgnored    int        `json:"files_ignored"`
	FilesConflicted int        `json:"files_conflicted"`
	FilesErrored    int        `json:"files_errored"`
	ErrorMessage    string     `json:"error_message"`
}

type SyncLogEntryDTO struct {
	ID          int64     `json:"id"`
	SyncLogID   int64     `json:"sync_log_id"`
	MappingID   int64     `json:"mapping_id"`
	Timestamp   time.Time `json:"timestamp" ts_type:"string"`
	Action      string    `json:"action"`
	WasConflict bool      `json:"was_conflict"`
	FilePath    string    `json:"file_path"`
	Detail      string    `json:"detail"`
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

// DuplicateCatalog creates a deep copy of a catalog including filters and mappings
func (a *App) DuplicateCatalog(id int64) (CatalogDTO, error) {
	var empty CatalogDTO

	// Get original catalog
	orig, err := a.statePort.GetCatalog(id)
	if err != nil {
		return empty, fmt.Errorf("failed to get catalog: %v", err)
	}

	// Create new catalog
	newCat := *orig
	newCat.ID = 0
	newCat.Name = orig.Name + " (Copy)"
	newCatID, err := a.statePort.CreateCatalog(newCat)
	if err != nil {
		return empty, fmt.Errorf("failed to create duplicated catalog: %v", err)
	}

	// Duplicate catalog filters
	catFilters, _ := a.statePort.GetFiltersForCatalog(id)
	if len(catFilters) > 0 {
		for i := range catFilters {
			catFilters[i].CatalogID = &newCatID
			catFilters[i].ID = 0
		}
		_ = a.statePort.SaveFiltersForCatalog(newCatID, catFilters)
	}

	// Duplicate mappings and their filters
	mappings, _ := a.statePort.GetMappingsForCatalog(id)
	for _, m := range mappings {
		origMapID := m.ID
		
		newMap := m
		newMap.ID = 0
		newMap.CatalogID = newCatID
		newMapID, err := a.statePort.CreateMapping(newMap)
		if err != nil {
			continue // Log error?
		}

		mapFilters, _ := a.statePort.GetFiltersForMapping(origMapID)
		if len(mapFilters) > 0 {
			for i := range mapFilters {
				mapFilters[i].MappingID = &newMapID
				mapFilters[i].ID = 0
			}
			_ = a.statePort.SaveFiltersForMapping(newMapID, mapFilters)
		}
	}

	// Return the new catalog DTO
	// We just fetch it using our existing flow so it includes filters
	catalogs, err := a.ListCatalogs()
	if err != nil {
		return empty, err
	}
	for _, c := range catalogs {
		if c.ID == newCatID {
			return c, nil
		}
	}

	return empty, fmt.Errorf("duplicated catalog not found")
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
			IsActive:           m.IsActive,
			SortOrder:          m.SortOrder,
			Filters:            filterDTOs,
		})
	}
	return dtos, nil
}

func (a *App) getCredentials(mappingID int64, side string) map[string]string {
	if a.secretStore == nil {
		return nil
	}
	val, err := a.secretStore.Fetch(fmt.Sprintf("mapping_%d_%s", mappingID, side))
	if err == nil && val != "" {
		var creds map[string]string
		_ = json.Unmarshal([]byte(val), &creds)
		return creds
	}
	return nil
}

// ReorderMappings updates the sort_order of the given mapping IDs.
// The array should contain mapping IDs in the desired order.
func (a *App) ReorderMappings(orderedIDs []int64) error {
	for i, id := range orderedIDs {
		m, err := a.statePort.GetMapping(id)
		if err != nil {
			return fmt.Errorf("failed to get mapping %d: %w", id, err)
		}
		m.SortOrder = i
		if err := a.statePort.UpdateMapping(*m); err != nil {
			return fmt.Errorf("failed to update mapping %d: %w", id, err)
		}
	}
	return nil
}


func isSubPath(parent, child string) bool {
	if parent == "" || child == "" {
		return false
	}
	parent = filepath.Clean(parent)
	child = filepath.Clean(child)

	parentLower := strings.ToLower(parent)
	childLower := strings.ToLower(child)

	if parentLower == childLower {
		return true
	}

	if !strings.HasSuffix(parentLower, string(os.PathSeparator)) {
		parentLower += string(os.PathSeparator)
	}

	return strings.HasPrefix(childLower, parentLower)
}

// ValidateMapping checks a mapping against existing mappings in its catalog for overlaps.
func (a *App) ValidateMapping(dto MappingDTO) ([]OverlapWarningDTO, error) {
	warnings := []OverlapWarningDTO{}
	
	if isSubPath(dto.SourcePath, a.appDataDir) || isSubPath(a.appDataDir, dto.SourcePath) {
		warnings = append(warnings, OverlapWarningDTO{
			Mapping1Name: dto.Name,
			Mapping2Name: "System Configuration",
			Description:  "Source path overlaps with the application's internal database directory. You should exclude this or choose a different path to prevent syncing issues with app state.",
		})
	}
	if isSubPath(dto.DestinationPath, a.appDataDir) || isSubPath(a.appDataDir, dto.DestinationPath) {
		warnings = append(warnings, OverlapWarningDTO{
			Mapping1Name: dto.Name,
			Mapping2Name: "System Configuration",
			Description:  "Destination path overlaps with the application's internal database directory. You should exclude this or choose a different path to prevent syncing issues with app state.",
		})
	}
	
	mappings, err := a.GetMappings(dto.CatalogID)
	if err != nil {
		return warnings, err
	}
	
	for _, m := range mappings {
		if m.ID == dto.ID || !m.IsActive {
			continue
		}
		
		srcOverlap := isSubPath(dto.SourcePath, m.SourcePath) || isSubPath(m.SourcePath, dto.SourcePath)
		dstOverlap := isSubPath(dto.DestinationPath, m.DestinationPath) || isSubPath(m.DestinationPath, dto.DestinationPath)
		
		if srcOverlap && dstOverlap {
			warnings = append(warnings, OverlapWarningDTO{
				Mapping1Name: dto.Name,
				Mapping2Name: m.Name,
				Description:  fmt.Sprintf("Redundant mapping: Paths completely overlap with '%s'.", m.Name),
			})
		} else if dstOverlap {
			warnings = append(warnings, OverlapWarningDTO{
				Mapping1Name: dto.Name,
				Mapping2Name: m.Name,
				Description:  fmt.Sprintf("Destination conflict: Both map to overlapping destinations ('%s' and '%s').", dto.DestinationPath, m.DestinationPath),
			})
		}
	}
	return warnings, nil
}

func (a *App) checkCatalogOverlaps(catalogID int64) error {
	mappings, err := a.GetMappings(catalogID)
	if err != nil {
		return err
	}
	for i, m1 := range mappings {
		if !m1.IsActive {
			continue
		}
		for j := i + 1; j < len(mappings); j++ {
			m2 := mappings[j]
			if !m2.IsActive {
				continue
			}
			
			srcOverlap := isSubPath(m1.SourcePath, m2.SourcePath) || isSubPath(m2.SourcePath, m1.SourcePath)
			dstOverlap := isSubPath(m1.DestinationPath, m2.DestinationPath) || isSubPath(m2.DestinationPath, m1.DestinationPath)
			
			if srcOverlap && dstOverlap {
				return fmt.Errorf("redundant overlap detected between active mappings '%s' and '%s'", m1.Name, m2.Name)
			} else if dstOverlap {
				return fmt.Errorf("destination overlap (fan-in conflict) detected between active mappings '%s' and '%s'", m1.Name, m2.Name)
			}
		}
	}
	return nil
}

// SaveMapping creates or updates a mapping.
func (a *App) SaveMapping(dto MappingDTO) (MappingDTO, error) {
	m := port.Mapping{
		ID:                 dto.ID,
		CatalogID:          dto.CatalogID,
		Name:               dto.Name,
		SourceType:         dto.SourceType,
		SourcePath:         dto.SourcePath,
		DestinationType:    dto.DestinationType,
		DestinationPath:    dto.DestinationPath,
		ComparisonStrategy: dto.ComparisonStrategy,
		IsActive:           dto.IsActive,
		SortOrder:          dto.SortOrder,
	}

	if m.ID == 0 {
		id, err := a.statePort.CreateMapping(m)
		if err != nil {
			return dto, fmt.Errorf("failed to create mapping: %v", err)
		}
		dto.ID = id
	} else {
		if err := a.statePort.UpdateMapping(m); err != nil {
			return dto, fmt.Errorf("failed to update mapping: %v", err)
		}
	}

	// Handle Credentials
	saveCreds := func(side string, newCreds map[string]string) {
		if len(newCreds) == 0 {
			return
		}
		// Merge with existing
		if existing := a.getCredentials(dto.ID, side); existing != nil {
			for k, v := range existing {
				if newCreds[k] == "" {
					newCreds[k] = v // Keep existing if new is blank
				}
			}
		}
		b, _ := json.Marshal(newCreds)
		_ = a.secretStore.Store(fmt.Sprintf("mapping_%d_%s", dto.ID, side), string(b))
	}

	saveCreds("source", dto.SourceCredentials)
	saveCreds("dest", dto.DestinationCredentials)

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

	if err := a.statePort.SaveFiltersForMapping(dto.ID, rules); err != nil {
		return dto, fmt.Errorf("failed to save filters: %v", err)
	}

	return dto, nil
}

// DeleteMapping deletes a mapping.
func (a *App) DeleteMapping(id int64) error {
	return a.statePort.DeleteMapping(id)
}

// DuplicateMapping creates a deep copy of a mapping including filters
func (a *App) DuplicateMapping(id int64) (MappingDTO, error) {
	var empty MappingDTO

	// Get original mapping
	orig, err := a.statePort.GetMapping(id)
	if err != nil {
		return empty, fmt.Errorf("failed to get mapping: %v", err)
	}

	// Create new mapping
	newMap := *orig
	newMap.ID = 0
	newMap.Name = orig.Name + " (Copy)"
	newMapID, err := a.statePort.CreateMapping(newMap)
	if err != nil {
		return empty, fmt.Errorf("failed to create duplicated mapping: %v", err)
	}

	// Duplicate filters
	mapFilters, _ := a.statePort.GetFiltersForMapping(id)
	if len(mapFilters) > 0 {
		for i := range mapFilters {
			mapFilters[i].MappingID = &newMapID
			mapFilters[i].ID = 0
		}
		_ = a.statePort.SaveFiltersForMapping(newMapID, mapFilters)
	}

	// Return the new mapping DTO
	// We just fetch it using our existing flow so it includes filters
	mappings, err := a.GetMappings(orig.CatalogID)
	if err != nil {
		return empty, err
	}
	for _, m := range mappings {
		if m.ID == newMapID {
			return m, nil
		}
	}

	return empty, fmt.Errorf("duplicated mapping not found")
}

// RunScan runs a dry run scan to generate a preview. session by scanning the mapping
func (a *App) RunScan(catalogID int64) (string, error) {
	if err := a.checkCatalogOverlaps(catalogID); err != nil {
		return "", fmt.Errorf("cannot run scan: %v", err)
	}

	ctx, cancel := context.WithCancel(a.ctx)
	a.syncMu.Lock()
	a.syncCancel = cancel
	a.syncMu.Unlock()

	defer func() {
		a.syncMu.Lock()
		a.syncCancel = nil
		a.syncMu.Unlock()
		cancel()
	}()

	mappings, err := a.statePort.GetMappingsForCatalog(catalogID)
	if err != nil {
		return "", fmt.Errorf("failed to get mappings: %v", err)
	}

	if len(mappings) == 0 {
		return "", fmt.Errorf("no mappings found for catalog %d", catalogID)
	}

	var activeMappings []port.Mapping
	for _, m := range mappings {
		if m.IsActive {
			activeMappings = append(activeMappings, m)
		}
	}

	if len(activeMappings) == 0 {
		return "", fmt.Errorf("no active mappings found for catalog %d", catalogID)
	}

	var allItems []port.PreviewItem
	catalogFilters, _ := a.statePort.GetFiltersForCatalog(catalogID)

	catalog, err := a.statePort.GetCatalog(catalogID)
	if err != nil {
		return "", fmt.Errorf("failed to get catalog: %v", err)
	}

	syncMode := catalog.SyncMode

	var prevSourceCount, prevDestCount int
	var prevTotalComparisons, prevSrcCompleted, prevDstCompleted int

	totalMappings := len(activeMappings)

	for i, mapping := range activeMappings {
		srcCreds := a.getCredentials(mapping.ID, "source")
		source, err := a.storageFactory.CreateAdapter(mapping.SourceType, mapping.SourcePath, srcCreds)
		if err != nil {
			return "", fmt.Errorf("failed to create source adapter for mapping %d: %v", mapping.ID, err)
		}

		destCreds := a.getCredentials(mapping.ID, "dest")
		dest, err := a.storageFactory.CreateAdapter(mapping.DestinationType, mapping.DestinationPath, destCreds)
		if err != nil {
			return "", fmt.Errorf("failed to create dest adapter for mapping %d: %v", mapping.ID, err)
		}

		mappingFilters, _ := a.statePort.GetFiltersForMapping(mapping.ID)
		allFilters := append(catalogFilters, mappingFilters...)

		var currentSourceCount, currentDestCount int
		var currentTotalComparisons, currentSrcCompleted, currentDstCompleted int

		opts := port.ScanOptions{
			CaseSensitivity: catalog.CaseSensitivity,
			OnProgress: func(sourceCount int, destCount int, phase string, totalComparisons int, srcCompleted int, dstCompleted int) {
				currentSourceCount = sourceCount
				currentDestCount = destCount
				currentTotalComparisons = totalComparisons
				currentSrcCompleted = srcCompleted
				currentDstCompleted = dstCompleted

				a.emitEvent("scan-progress", map[string]interface{}{
					"sourceCount":          prevSourceCount + sourceCount,
					"destCount":            prevDestCount + destCount,
					"phase":                phase,
					"totalComparisons":     prevTotalComparisons + totalComparisons,
					"srcCompleted":         prevSrcCompleted + srcCompleted,
					"dstCompleted":         prevDstCompleted + dstCompleted,
					"mappingName":          mapping.Name,
					"mappingIndex":         i + 1,
					"totalMappings":        totalMappings,
				})
			},
			OnHashing: func(side string, path string, bytesProcessed int64, totalBytes int64) {
				a.emitEvent("scan-hashing", map[string]interface{}{
					"side":           side,
					"path":           path,
					"bytesProcessed": bytesProcessed,
					"totalBytes":     totalBytes,
				})
			},
		}

		items, err := a.syncEngine.Scan(ctx, source, dest, mapping, allFilters, syncMode, opts)
		if err != nil {
			return "", fmt.Errorf("scan failed for mapping %d: %v", mapping.ID, err)
		}

		prevSourceCount += currentSourceCount
		prevDestCount += currentDestCount
		prevTotalComparisons += currentTotalComparisons
		prevSrcCompleted += currentSrcCompleted
		prevDstCompleted += currentDstCompleted

		allItems = append(allItems, items...)
	}

	sessionID := uuid.New().String()

	for i := range allItems {
		allItems[i].PreviewID = sessionID
	}

	if err := a.statePort.SavePreviewItems(allItems); err != nil { //nolint:errcheck
		return "", fmt.Errorf("failed to save preview items: %v", err)
	}

	return sessionID, nil
}

// SelectDirectory opens a native OS folder picker dialog and returns the selected path.
// It returns an empty string if the user cancels.
func (a *App) SelectDirectory() (string, error) {
	if a.wailsApp == nil {
		return "", fmt.Errorf("application not initialized")
	}
	dialog := a.wailsApp.Dialog.OpenFile().
		SetTitle("Select Folder").
		CanChooseDirectories(true).
		CanChooseFiles(false)
	if a.mainWindow != nil {
		dialog.AttachToWindow(a.mainWindow)
	}
	path, err := dialog.PromptForSingleSelection()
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
	items, err := a.statePort.GetPreviewItems(previewID, 0, 1000000)
	if err != nil {
		return nil, fmt.Errorf("failed to get preview items: %v", err)
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("preview session not found or expired")
	}

	mappingNames := make(map[int64]string)

	dtos := make([]PreviewItemDTO, 0, len(items))
	for _, it := range items {
		name, exists := mappingNames[it.MappingID]
		if !exists {
			if m, err := a.statePort.GetMapping(it.MappingID); err == nil {
				name = m.Name
			} else {
				name = fmt.Sprintf("Mapping %d", it.MappingID)
			}
			mappingNames[it.MappingID] = name
		}

		dtos = append(dtos, PreviewItemDTO{
			ID:                   it.ID,
			MappingName:          name,
			RelativePath:         it.RelativePath,
			Status:               it.Status,
			ProposedAction:       it.ProposedAction,
			ChosenAction:         it.ChosenAction,
			SizeBytes:            it.SizeBytes,
			SourceSizeBytes:      it.SourceSizeBytes,
			DestinationSizeBytes: it.DestinationSizeBytes,
			SourceModified:       it.SourceModified,
			DestinationModified:  it.DestinationModified,
			Detail:               it.Detail,
		})
	}
	return dtos, nil
}

type SyncSummary struct {
	FilesCopied      int    `json:"files_copied"`
	FilesDeleted     int    `json:"files_deleted"`
	BytesCopied      int64  `json:"bytes_copied"`
	BytesDeleted     int64  `json:"bytes_deleted"`
	TotalItems       int    `json:"total_items"`
	TotalBytes       int64  `json:"total_bytes"`
	FilesUnprocessed int    `json:"files_unprocessed"`
	BytesUnprocessed int64  `json:"bytes_unprocessed"`
	FilesScanned     int    `json:"files_scanned"`
	Status           string  `json:"status"`
	ErrorMessage     string  `json:"error_message,omitempty"`
	IsDryRun         bool    `json:"is_dry_run"`
	SyncLogID        int64   `json:"sync_log_id"`
	FilesErrored     int     `json:"files_errored"`
	DurationSeconds  float64 `json:"duration_seconds"`
}

// Sync executes the sync plan
func (a *App) Sync(previewID string, dryRun bool, chosenActions map[int64]string) (*SyncSummary, error) {
	// Apply UI modifications directly to the database in a single transaction
	if err := a.statePort.UpdatePreviewItemActions(chosenActions); err != nil {
		return nil, fmt.Errorf("failed to apply action overrides: %v", err)
	}

	// We stream the data, so we don't fetch all items. 
	// To get the mappingID for the SyncLog (which requires a catalog_id), 
	// we just query the first mapping involved in the preview.
	mappingIDs, err := a.statePort.GetMappingsInPreview(previewID)
	if err != nil || len(mappingIDs) == 0 {
		return nil, fmt.Errorf("preview session not found or empty")
	}

	mapping, err := a.statePort.GetMapping(mappingIDs[0])
	if err != nil {
		return nil, fmt.Errorf("failed to resolve catalog id from mapping: %v", err)
	}

	catalog, err := a.statePort.GetCatalog(mapping.CatalogID)
	if err != nil {
		return nil, fmt.Errorf("failed to get catalog: %v", err)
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
		return nil, fmt.Errorf("failed to create sync log: %v", err)
	}

	filesCopied := 0
	filesDeleted := 0
	filesErrored := 0
	var bytesCopied int64 = 0
	var bytesDeleted int64 = 0

	// Pre-calculate totals for items that will actually be processed from DB directly
	filesScanned, totalItems, totalBytes, _ := a.statePort.GetSyncTotals(previewID)

	processedItems := 0
	var processedBytes int64 = 0

	progressCallback := func(item port.PreviewItem, execErr error) {
		if item.ChosenAction == "copy_to_dest" || item.ChosenAction == "copy_to_source" ||
			item.ChosenAction == "delete_dest" || item.ChosenAction == "delete_source" {
			processedItems++
			if item.ChosenAction == "copy_to_dest" || item.ChosenAction == "copy_to_source" {
				processedBytes += item.SizeBytes
			}
		}

		// Log each item as it is processed
		detail := "success"
		errorStr := ""
		if execErr != nil {
			detail = execErr.Error()
			errorStr = execErr.Error()
		}

		entry := port.SyncLogEntry{
			SyncLogID:   logID,
			MappingID:   item.MappingID,
			Timestamp:   time.Now(),
			Action:      item.ChosenAction,
			FilePath:    item.RelativePath,
			Detail:      detail,
			WasConflict: item.Status == "conflict",
		}

		if dryRun {
			entry.Detail = "(DRY RUN) " + entry.Detail
			// Simulate realistic file processing time for UI
			delay := 5 * time.Millisecond
			switch item.ChosenAction {
			case "copy_to_dest", "copy_to_source":
				// Base delay + 50ms per MB (max 1s)
				mb := float64(item.SizeBytes) / (1024 * 1024)
				calcDelay := 10 + int(mb*50)
				if calcDelay > 1000 {
					calcDelay = 1000
				}
				delay = time.Duration(calcDelay) * time.Millisecond
			case "delete_dest", "delete_source":
				delay = 20 * time.Millisecond
			}
			// 10x faster for dry run testing
			time.Sleep(delay / 10)
		}

		_ = a.logPort.WriteLogEntry(entry)

		if execErr == nil {
			switch item.ChosenAction {
			case "copy_to_dest", "copy_to_source":
				filesCopied++
				bytesCopied += item.SizeBytes
			case "delete_dest", "delete_source":
				filesDeleted++
				bytesDeleted += item.SizeBytes
			}
		} else {
			filesErrored++
		}

		a.emitEvent("sync_progress", map[string]interface{}{
			"processed_items": processedItems,
			"total_items":     totalItems,
			"processed_bytes": processedBytes,
			"total_bytes":     totalBytes,
			"current_file":    item.RelativePath,
			"current_file_size": item.SizeBytes,
			"current_file_processed_bytes": item.SizeBytes,
			"action":          item.ChosenAction,
			"error":           errorStr,
		})
	}

	var lastEmit time.Time

	chunkProgressCallback := func(item port.PreviewItem, bytesCopied int64) {
		if !a.isTest {
			now := time.Now()
			// Throttle events to max 20 times per second to prevent Wails IPC flooding
			if now.Sub(lastEmit) < 50*time.Millisecond && bytesCopied < item.SizeBytes {
				return
			}
			lastEmit = now

			a.emitEvent("sync_progress", map[string]interface{}{
				"processed_items": processedItems + 1,
				"total_items":     totalItems,
				"processed_bytes": processedBytes + bytesCopied,
				"total_bytes":     totalBytes,
				"current_file":    item.RelativePath,
				"current_file_size": item.SizeBytes,
				"current_file_processed_bytes": bytesCopied,
				"action":          item.ChosenAction,
				"error":           "",
			})
		}
	}

	itemStartCallback := func(item port.PreviewItem) {
		a.emitEvent("sync_progress", map[string]interface{}{
			"processed_items": processedItems + 1,
			"total_items":     totalItems,
			"processed_bytes": processedBytes,
			"total_bytes":     totalBytes,
			"current_file":    item.RelativePath,
			"current_file_size": item.SizeBytes,
			"current_file_processed_bytes": 0,
			"action":          item.ChosenAction,
			"error":           "",
		})
	}

	opts := port.ExecuteOptions{
		DryRun:          dryRun,
		CaseSensitivity: catalog.CaseSensitivity,
		OnItemStart:     itemStartCallback,
		OnProgress:      progressCallback,
		OnChunkProgress: chunkProgressCallback,
	}

	syncCtx, cancel := context.WithCancel(a.ctx)
	a.syncMu.Lock()
	a.syncCancel = cancel
	a.syncMu.Unlock()

	var finalExecErr error

	for _, mID := range mappingIDs {
		m, mapErr := a.statePort.GetMapping(mID)
		if mapErr != nil {
			finalExecErr = fmt.Errorf("failed to get mapping %d: %v", mID, mapErr)
			break
		}

		srcCreds := a.getCredentials(m.ID, "source")
		destCreds := a.getCredentials(m.ID, "dest")
		source, _ := a.storageFactory.CreateAdapter(m.SourceType, m.SourcePath, srcCreds)
		dest, _ := a.storageFactory.CreateAdapter(m.DestinationType, m.DestinationPath, destCreds)

		catalogFilters, _ := a.statePort.GetFiltersForCatalog(m.CatalogID)
		mappingFilters, _ := a.statePort.GetFiltersForMapping(m.ID)
		allFilters := append(catalogFilters, mappingFilters...)
		opts.Filters = allFilters

		offset := 0
		limit := 1000
		for {
			chunkItems, err := a.statePort.GetPreviewItemsByMapping(previewID, m.ID, offset, limit)
			if err != nil {
				finalExecErr = fmt.Errorf("failed to get preview items for mapping %d: %w", m.ID, err)
				break
			}
			if len(chunkItems) == 0 {
				break
			}
			
			err = a.syncEngine.Execute(syncCtx, source, dest, chunkItems, opts)
			if err != nil {
				finalExecErr = err
				break
			}
			
			offset += limit
		}
		
		if finalExecErr != nil {
			break
		}
	}

	a.syncMu.Lock()
	a.syncCancel = nil
	a.syncMu.Unlock()
	cancel()

	// Finalize SyncLog
	syncLog.ID = logID
	now = time.Now()
	syncLog.FinishedAt = &now
	syncLog.FilesCopied = filesCopied
	syncLog.FilesDeleted = filesDeleted
	syncLog.FilesErrored = filesErrored

	if finalExecErr != nil {
		if errors.Is(finalExecErr, context.Canceled) {
			syncLog.Status = "cancelled"
		} else {
			syncLog.Status = "failed"
			syncLog.ErrorMessage = finalExecErr.Error()
		}
	} else {
		syncLog.Status = "success"
	}

	_ = a.logPort.UpdateSyncLog(syncLog)

	if finalExecErr != nil && !errors.Is(finalExecErr, context.Canceled) {
		return nil, fmt.Errorf("sync execution failed: %v", finalExecErr)
	}

	// Clean up session from DB
	_ = a.statePort.DeletePreview(previewID)

	summary := &SyncSummary{
		FilesCopied:      filesCopied,
		FilesDeleted:     filesDeleted,
		BytesCopied:      bytesCopied,
		BytesDeleted:     bytesDeleted,
		TotalItems:       totalItems,
		TotalBytes:       totalBytes,
		FilesScanned:     filesScanned,
		FilesUnprocessed: totalItems - processedItems,
		BytesUnprocessed: totalBytes - processedBytes,
		Status:           syncLog.Status,
		ErrorMessage:     syncLog.ErrorMessage,
		IsDryRun:         dryRun,
		SyncLogID:        logID,
		FilesErrored:     filesErrored,
		DurationSeconds:  now.Sub(syncLog.StartedAt).Seconds(),
	}
	return summary, nil
}

// GetSyncLogs returns the sync history for a given catalog.
func (a *App) GetSyncLogs(catalogID int64, limit int) ([]SyncLogDTO, error) {
	if limit <= 0 {
		limit = 50
	}
	logs, err := a.logPort.GetSyncLogs(catalogID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get sync logs: %v", err)
	}

	dtos := make([]SyncLogDTO, 0, len(logs))
	for _, l := range logs {
		dtos = append(dtos, SyncLogDTO{
			ID:              l.ID,
			CatalogID:       l.CatalogID,
			StartedAt:       l.StartedAt,
			FinishedAt:      l.FinishedAt,
			Status:          l.Status,
			FilesCopied:     l.FilesCopied,
			FilesDeleted:    l.FilesDeleted,
			FilesIgnored:    l.FilesIgnored,
			FilesConflicted: l.FilesConflicted,
			FilesErrored:    l.FilesErrored,
			ErrorMessage:    l.ErrorMessage,
		})
	}
	return dtos, nil
}

// GetSyncLogEntries returns the detailed entries for a specific sync run.
func (a *App) GetSyncLogEntries(syncLogID int64, offset, limit int) ([]SyncLogEntryDTO, error) {
	if limit <= 0 {
		limit = 1000
	}
	entries, err := a.logPort.GetSyncLogEntries(syncLogID, offset, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get sync log entries: %v", err)
	}

	dtos := make([]SyncLogEntryDTO, 0, len(entries))
	for _, e := range entries {
		dtos = append(dtos, SyncLogEntryDTO{
			ID:          e.ID,
			SyncLogID:   e.SyncLogID,
			MappingID:   e.MappingID,
			Timestamp:   e.Timestamp,
			Action:      e.Action,
			WasConflict: e.WasConflict,
			FilePath:    e.FilePath,
			Detail:      e.Detail,
		})
	}
	return dtos, nil
}

// ExportSyncLogCSV exports the entire log to a user-selected CSV file
func (a *App) ExportSyncLogCSV(syncLogID int64) error {
	if a.wailsApp == nil {
		return fmt.Errorf("application not initialized")
	}
	dialog := a.wailsApp.Dialog.SaveFile().
		SetMessage("Export Sync Log").
		SetFilename(fmt.Sprintf("synclog_%d.csv", syncLogID)).
		AddFilter("CSV Files", "*.csv")
	if a.mainWindow != nil {
		dialog.AttachToWindow(a.mainWindow)
	}
	filePath, err := dialog.PromptForSingleSelection()

	if err != nil {
		return fmt.Errorf("failed to open save dialog: %v", err)
	}
	if filePath == "" {
		return nil // User cancelled
	}

	entries, err := a.logPort.GetSyncLogEntries(syncLogID, 0, 10000000)
	if err != nil {
		return fmt.Errorf("failed to get log entries: %v", err)
	}

	file, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create file: %v", err)
	}
	defer func() { _ = file.Close() }()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	_ = writer.Write([]string{"Timestamp", "Action", "Was Conflict", "File Path", "Detail"})

	for _, e := range entries {
		_ = writer.Write([]string{
			e.Timestamp.Format(time.RFC3339),
			e.Action,
			fmt.Sprintf("%t", e.WasConflict),
			e.FilePath,
			e.Detail,
		})
	}

	return nil
}

type ExportDataDTO struct {
	Catalogs []CatalogDTO      `json:"catalogs"`
	Mappings []MappingDTO      `json:"mappings"`
	Filters  []port.FilterRule `json:"filters"`
	Settings map[string]string `json:"settings"`
}

func (a *App) ExportData() (string, error) {
	if a.wailsApp == nil {
		return "", fmt.Errorf("application not initialized")
	}
	dialog := a.wailsApp.Dialog.SaveFile().
		SetMessage("Export File Synchronizer Data").
		SetFilename(fmt.Sprintf("file-sync-export-%s.json", time.Now().Format("20060102-150405"))).
		AddFilter("JSON Files (*.json)", "*.json")
	if a.mainWindow != nil {
		dialog.AttachToWindow(a.mainWindow)
	}
	filepath, err := dialog.PromptForSingleSelection()
	if err != nil {
		return "", err
	}
	if filepath == "" {
		return "Cancelled", nil
	}

	var data ExportDataDTO
	
	settings, err := a.statePort.GetAllSettings()
	if err != nil {
		return "", err
	}
	data.Settings = settings

	catalogs, err := a.ListCatalogs()
	if err != nil {
		return "", err
	}
	data.Catalogs = catalogs

	for _, cat := range catalogs {
		filters, _ := a.statePort.GetFiltersForCatalog(cat.ID)
		data.Filters = append(data.Filters, filters...)

		mappings, _ := a.GetMappings(cat.ID)
		data.Mappings = append(data.Mappings, mappings...)

		for _, m := range mappings {
			mFilters, _ := a.statePort.GetFiltersForMapping(m.ID)
			data.Filters = append(data.Filters, mFilters...)
		}
	}

	gFilters, _ := a.statePort.GetGlobalExcludes()
	data.Filters = append(data.Filters, gFilters...)

	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return "", err
	}

	err = os.WriteFile(filepath, jsonData, 0644)
	if err != nil {
		return "", err
	}

	return "Exported successfully", nil
}

func (a *App) ImportData() (string, error) {
	if a.wailsApp == nil {
		return "", fmt.Errorf("application not initialized")
	}
	dialog := a.wailsApp.Dialog.OpenFile().
		SetTitle("Import File Synchronizer Data").
		CanChooseFiles(true).
		CanChooseDirectories(false).
		AddFilter("JSON Files (*.json)", "*.json")
	if a.mainWindow != nil {
		dialog.AttachToWindow(a.mainWindow)
	}
	filepath, err := dialog.PromptForSingleSelection()
	if err != nil {
		return "", err
	}
	if filepath == "" {
		return "Cancelled", nil
	}

	jsonData, err := os.ReadFile(filepath)
	if err != nil {
		return "", err
	}

	var data ExportDataDTO
	if err := json.Unmarshal(jsonData, &data); err != nil {
		return "", err
	}

	// 1. Settings
	for k, v := range data.Settings {
		if err := a.statePort.SetSetting(k, v); err != nil {
			return "", fmt.Errorf("failed to import setting %s: %v", k, err)
		}
	}

	catalogIDMap := make(map[int64]int64)
	mappingIDMap := make(map[int64]int64)

	// 2. Import Catalogs
	for _, c := range data.Catalogs {
		oldID := c.ID
		newCat, err := a.SaveCatalog(CatalogDTO{
			Name:            c.Name + " (Imported)",
			Description:     c.Description,
			SyncMode:        c.SyncMode,
			CaseSensitivity: c.CaseSensitivity,
		})
		if err != nil {
			return "", fmt.Errorf("failed to import catalog %s: %v", c.Name, err)
		}
		catalogIDMap[oldID] = newCat.ID
	}

	// 3. Import Mappings
	for _, m := range data.Mappings {
		oldID := m.ID
		newCatID, ok := catalogIDMap[m.CatalogID]
		if !ok {
			continue
		}
		newMap, err := a.SaveMapping(MappingDTO{
			CatalogID:          newCatID,
			Name:               m.Name,
			SourceType:         m.SourceType,
			SourcePath:         m.SourcePath,
			DestinationType:    m.DestinationType,
			DestinationPath:    m.DestinationPath,
			ComparisonStrategy: m.ComparisonStrategy,
			IsActive:           m.IsActive,
			SortOrder:          m.SortOrder,
		})
		if err != nil {
			return "", fmt.Errorf("failed to import mapping %s: %v", m.Name, err)
		}
		mappingIDMap[oldID] = newMap.ID
	}

	// 4. Import Filters
	catalogFilters := make(map[int64][]port.FilterRule)
	mappingFilters := make(map[int64][]port.FilterRule)
	var globalFilters []port.FilterRule

	for _, f := range data.Filters {
		// Only set mappingID and catalogID pointers if they point to the newly created IDs.
		// Since we're using SaveFiltersForCatalog and SaveFiltersForMapping, the DB adapter 
		// actually ignores these fields and explicitly overrides them based on the parent ID.
		// However, it's good practice to set them correctly anyway.
		if f.CatalogID != nil {
			if newCatID, ok := catalogIDMap[*f.CatalogID]; ok {
				f.CatalogID = &newCatID
				catalogFilters[newCatID] = append(catalogFilters[newCatID], f)
			}
		} else if f.MappingID != nil {
			if newMapID, ok := mappingIDMap[*f.MappingID]; ok {
				f.MappingID = &newMapID
				mappingFilters[newMapID] = append(mappingFilters[newMapID], f)
			}
		} else {
			globalFilters = append(globalFilters, f)
		}
	}

	for catID, filters := range catalogFilters {
		if err := a.statePort.SaveFiltersForCatalog(catID, filters); err != nil {
			return "", fmt.Errorf("failed to import catalog filters: %v", err)
		}
	}
	for mapID, filters := range mappingFilters {
		if err := a.statePort.SaveFiltersForMapping(mapID, filters); err != nil {
			return "", fmt.Errorf("failed to import mapping filters: %v", err)
		}
	}
	if len(globalFilters) > 0 {
		if err := a.statePort.SaveGlobalExcludes(globalFilters); err != nil {
			return "", fmt.Errorf("failed to import global filters: %v", err)
		}
	}

	return "Import successful. Please restart the application to see all changes.", nil
}

type UpdateInfoDTO struct {
	Available bool   `json:"available"`
	Version   string `json:"version"`
	URL       string `json:"url"`
	Notes     string `json:"notes"`
	Platform  string `json:"platform"`
}

// CheckForUpdate manually triggers an update check
func (a *App) CheckForUpdate() (UpdateInfoDTO, error) {
	if update.IsDevVersion(a.version) {
		return UpdateInfoDTO{Available: false}, nil
	}
	if a.updater == nil {
		return UpdateInfoDTO{}, fmt.Errorf("updater not initialized")
	}
	release, found, err := a.updater.CheckForUpdate(a.ctx, a.version)
	if err != nil {
		return UpdateInfoDTO{}, err
	}
	if !found {
		return UpdateInfoDTO{Available: false}, nil
	}
	
	a.latestRelease = release
	
	return UpdateInfoDTO{
		Available: true,
		Version:   release.Version,
		URL:       release.URL,
		Notes:     release.Notes,
		Platform:  a.updater.Platform(),
	}, nil
}

// OpenReleasePage opens the latest release page in the user's default browser.
func (a *App) OpenReleasePage() error {
	if a.updater == nil || a.latestRelease == nil {
		return fmt.Errorf("no update available or checked")
	}
	return a.updater.OpenReleasePage(a.latestRelease)
}

// PerformUpdate downloads and launches the platform installer (or opens the release page).
func (a *App) PerformUpdate() error {
	if a.updater == nil || a.latestRelease == nil {
		return fmt.Errorf("no update available or checked")
	}
	shouldQuit, err := a.updater.PerformUpdate(a.ctx, a.latestRelease)
	if err != nil {
		return err
	}
	if shouldQuit && a.wailsApp != nil {
		go func() {
			time.Sleep(300 * time.Millisecond)
			a.wailsApp.Quit()
		}()
	}
	return nil
}

// RestartApp gracefully quits the application so the user can restart it (or automatically if Wails supports it)
func (a *App) RestartApp() {
	exe, err := filepath.Abs(os.Args[0])
	if err == nil {
		cmd := exec.Command(exe, os.Args[1:]...)
		// Start the new process independently
		if err := cmd.Start(); err != nil {
			fmt.Printf("RestartApp: failed to start new process: %v\n", err)
		} else {
			fmt.Printf("RestartApp: started new process with PID %d\n", cmd.Process.Pid)
		}
		// Detach the process from the parent so it survives the exit
		go func() {
			_ = cmd.Wait()
		}()
	}
	if a.wailsApp != nil {
		a.wailsApp.Quit()
	}
}
