package main

import (
	"context"
	"time"

	"synchronizer/internal/port"
)

// App struct
type App struct {
	ctx       context.Context
	statePort port.StatePort
}

// NewApp creates a new App application struct
func NewApp(state port.StatePort) *App {
	return &App{
		statePort: state,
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

// RunScan returns a dummy preview session ID
func (a *App) RunScan(catalogID int64) string {
	// Simulate scan delay
	time.Sleep(1 * time.Second)
	return "preview-uuid-789"
}

// GetScanResults returns dummy scan results
func (a *App) GetScanResults(previewID string) []PreviewItemDTO {
	return []PreviewItemDTO{
		{ID: 1, RelativePath: "Q3_Report.pdf", Status: "different", ProposedAction: "copy_to_dest", ChosenAction: "copy_to_dest", SizeBytes: 1048576},
		{ID: 2, RelativePath: "budget_v2.xlsx", Status: "conflict", ProposedAction: "decide", ChosenAction: "decide", SizeBytes: 20480},
		{ID: 3, RelativePath: "old_notes.txt", Status: "deleted", ProposedAction: "delete_dest", ChosenAction: "delete_dest", SizeBytes: 1024},
		{ID: 4, RelativePath: "new_design.png", Status: "new", ProposedAction: "copy_to_dest", ChosenAction: "copy_to_dest", SizeBytes: 5000000},
	}
}

// Sync simulates a sync run
func (a *App) Sync(previewID string) string {
	time.Sleep(2 * time.Second)
	return "Sync completed successfully"
}
