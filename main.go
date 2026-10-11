package main

import (
	"embed"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"synchronizer/internal/adapter/sqlite"
	"synchronizer/internal/adapter/storage"
	"synchronizer/internal/adapter/secret"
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

	// Create application with options
	err = wails.Run(&options.App{
		Title:  fmt.Sprintf("File Synchronizer v%s", Version),
		Width:  1024,
		Height: 768,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.startup,
		OnBeforeClose:    app.beforeClose,
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: "com.cumminsd.file-synchronizer",
			OnSecondInstanceLaunch: func(secondInstanceData options.SecondInstanceData) {
				// We could log or focus window here, but Wails handles focus natively on some platforms
			},
		},
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		log.Fatal("Wails Error:", err)
	}
}
