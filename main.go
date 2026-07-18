package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"runtime"

	"synchronizer/internal/adapter/sqlite"
	"synchronizer/internal/adapter/storage"
	"synchronizer/internal/adapter/secret"
	"synchronizer/internal/engine"
	"synchronizer/internal/controller"
	"synchronizer/internal/ui"
)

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

func main() {
	os.Setenv("FYNE_LOG_LEVEL", "error")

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

	// Create an instance of the app structure (backend bridge)
	app := controller.NewApp(statePort, logPort, syncEngine, storageFactory, secretStore)

	ctx := context.Background()

	// 5. Start the Fyne UI
	ui.StartUI(ctx, app)
}
