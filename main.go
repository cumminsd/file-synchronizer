package main

import (
	"embed"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strconv"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"synchronizer/internal/adapter/secret"
	"synchronizer/internal/adapter/sqlite"
	"synchronizer/internal/adapter/storage"
	"synchronizer/internal/engine"
)

//go:embed all:web/dist
var assets embed.FS

func getAppDataDir() (string, error) {
	var appData string
	switch runtime.GOOS {
	case "windows":
		appData = os.Getenv("APPDATA")
		if appData == "" {
			return "", fmt.Errorf("APPDATA is not set")
		}
	case "darwin":
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		appData = filepath.Join(home, "Library", "Application Support")
	default:
		appData = os.Getenv("XDG_DATA_HOME")
		if appData == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			appData = filepath.Join(home, ".local", "share")
		}
	}

	dir := filepath.Join(appData, "file-synchronizer")
	if err := os.MkdirAll(dir, 0755); err != nil { //nolint:errcheck
		return "", err
	}
	return dir, nil
}

// Version of the application. Can be set via ldflags during build.
var Version = "0.1.0-dev"

func init() {
	if runtime.GOOS == "linux" {
		// Prevent WebKitGTK from aborting on Linux systems with GPU driver or GBM initialization issues
		// (e.g. pending reboot after NVIDIA driver upgrades, VMs, or headless environments).
		if _, exists := os.LookupEnv("WEBKIT_DISABLE_DMABUF_RENDERER"); !exists {
			_ = os.Setenv("WEBKIT_DISABLE_DMABUF_RENDERER", "1")
		}
	}
}

func main() {
	// 1. Resolve configuration paths
	appDataDir, err := getAppDataDir()
	if err != nil {
		log.Fatalf("Fatal Config Error: could not resolve application data directory: %v", err)
	}

	dbPath := filepath.Join(appDataDir, "app.db")
	logPath := filepath.Join(appDataDir, "app.log")

	// 1.5 Set up operational logger
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		log.Printf("Warning: failed to open log file %s: %v", logPath, err)
	} else {
		log.SetOutput(io.MultiWriter(os.Stdout, logFile))
		defer func() { _ = logFile.Close() }()
	}

	// 2. Open DB and run migrations
	db, err := sqlite.Open(dbPath)
	if err != nil {
		log.Fatalf("Fatal Startup Error: failed to open database at %s: %v", dbPath, err)
	}
	defer db.Close() //nolint:errcheck

	if err := sqlite.Migrate(db); err != nil {
		log.Fatalf("Fatal Startup Error: database migration failed: %v", err)
	}
	log.Printf("Successfully migrated database at %s", dbPath)

	// 3. Initialize Adapters
	statePort := sqlite.NewStateAdapter(db)
	logPort := sqlite.NewLogAdapter(db)
	secretStore := secret.NewKeyringStore()

	// 4. Initialize Core engines and CatalogManager...
	syncEngine := engine.NewSyncEngine(statePort)
	storageFactory := storage.NewDefaultStorageFactory()

	// Create an instance of the app structure (Wails backend bridge)
	app := NewApp(statePort, logPort, syncEngine, storageFactory, secretStore, Version, appDataDir)

	// Resolve saved window size and position
	winWidth, winHeight := 1024, 768
	if wStr, err := statePort.GetSetting("window.width"); err == nil {
		if w, err := strconv.Atoi(wStr); err == nil && w >= 640 {
			winWidth = w
		}
	}
	if hStr, err := statePort.GetSetting("window.height"); err == nil {
		if h, err := strconv.Atoi(hStr); err == nil && h >= 480 {
			winHeight = h
		}
	}

	var mainWindow *application.WebviewWindow

	// Create Wails v3 application
	wailsApp := application.New(application.Options{
		Name:        "File Synchronizer",
		Description: "Cross-platform file synchronization application",
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Services: []application.Service{
			application.NewService(app),
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "com.cumminsd.file-synchronizer",
			OnSecondInstanceLaunch: func(data application.SecondInstanceData) {
				if mainWindow != nil {
					mainWindow.UnMinimise()
					mainWindow.Show()
					mainWindow.Focus()
				}
			},
		},
	})

	windowOpts := application.WebviewWindowOptions{
		Title:            fmt.Sprintf("File Synchronizer v%s", Version),
		Width:            winWidth,
		Height:           winHeight,
		MinWidth:         640,
		MinHeight:        480,
		BackgroundColour: application.NewRGBA(27, 38, 54, 255),
	}

	// Workaround: Linux/GTK window managers misinterpret SetPosition,
	// causing window drift. We skip restoring position on Linux to let the WM handle it.
	if runtime.GOOS != "linux" {
		if xStr, err := statePort.GetSetting("window.x"); err == nil {
			if yStr, err := statePort.GetSetting("window.y"); err == nil {
				if x, err := strconv.Atoi(xStr); err == nil {
					if y, err := strconv.Atoi(yStr); err == nil {
						windowOpts.InitialPosition = application.WindowXY
						windowOpts.X = x
						windowOpts.Y = y
					}
				}
			}
		}
	}

	mainWindow = wailsApp.Window.NewWithOptions(windowOpts)
	app.SetWailsApp(wailsApp)
	app.SetWindow(mainWindow)

	mainWindow.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		app.saveWindowState()
	})

	if err := wailsApp.Run(); err != nil {
		log.Fatal("Wails Error:", err)
	}
}
