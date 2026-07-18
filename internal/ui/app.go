package ui

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"synchronizer/internal/controller"
)

type UIApp struct {
	App         fyne.App
	Window      fyne.Window
	Backend     BackendController
}

// BackendController defines the interface that the UI needs from the backend app
type BackendController interface {
	CancelSync()
	ListCatalogs() ([]controller.CatalogDTO, error)
	GetMappings(catalogID int64) ([]controller.MappingDTO, error)
	RunScan(catalogID int64, progressCb func(src, dest int)) (string, error)
	GetScanResults(previewID string) ([]controller.PreviewItemDTO, error)
	Sync(previewID string, dryRun bool, chosenActions map[int64]string, progressCb func(controller.SyncProgress)) (*controller.SyncSummary, error)
	SaveCatalog(dto controller.CatalogDTO) (controller.CatalogDTO, error)
	DeleteCatalog(id int64) error
	SaveMapping(dto controller.MappingDTO) (controller.MappingDTO, error)
	DeleteMapping(id int64) error
	GetSetting(key string) (string, error)
	SetSetting(key, value string) error
	GetSyncLogs(catalogID int64, limit int) ([]controller.SyncLogDTO, error)
	GetSyncLogEntries(syncLogID int64, offset, limit int) ([]controller.SyncLogEntryDTO, error)
	ExportSyncLogCSV(syncLogID int64, filePath string) error
}

// StartUI initializes and runs the Fyne application
func StartUI(ctx context.Context, backend BackendController) {
	a := app.NewWithID("com.cumminsd.file-synchronizer")
	
	themeStr, _ := backend.GetSetting("app.theme")
	if themeStr == "light" {
		a.Settings().SetTheme(theme.LightTheme())
	} else {
		a.Settings().SetTheme(&SyncTheme{})
	}
	
	w := a.NewWindow("File Synchronizer")
	wStr, _ := backend.GetSetting("window.width")
	hStr, _ := backend.GetSetting("window.height")
	resized := false
	if wStr != "" && hStr != "" {
		ww, _ := strconv.ParseFloat(wStr, 32)
		hh, _ := strconv.ParseFloat(hStr, 32)
		if ww > 0 && hh > 0 {
			w.Resize(fyne.NewSize(float32(ww), float32(hh)))
			resized = true
		}
	}
	if !resized {
		w.Resize(fyne.NewSize(1024, 768))
	}
	
	w.SetOnClosed(func() {
		width := fmt.Sprintf("%f", w.Canvas().Size().Width)
		height := fmt.Sprintf("%f", w.Canvas().Size().Height)
		_ = backend.SetSetting("window.width", width)
		_ = backend.SetSetting("window.height", height)
	})

	u := &UIApp{
		App:     a,
		Window:  w,
		Backend: backend,
	}

	workspace := NewWorkspace(u)
	sidebar := NewSidebar(u, workspace)
	// Kickoff loading catalogs slightly after the event loop starts
	// to ensure Fyne doesn't throw a thread warning.
	go func() {
		// Wait 500ms to ensure Fyne's OpenGL context and main thread are fully established
		time.Sleep(500 * time.Millisecond)
		fyne.Do(func() {
			sidebar.LoadCatalogs()
		})
	}()

	split := container.NewHSplit(sidebar.container, workspace.Container)
	split.Offset = 0.25 // Sidebar takes 25%

	w.SetContent(split)

	// The application starts here and blocks until closed
	w.ShowAndRun()
}
