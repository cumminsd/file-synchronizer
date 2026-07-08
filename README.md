# File Synchronizer

## About
File Synchronizer is a cross-platform desktop application built with Go (backend) and Wails (frontend). It synchronizes files across local, external, network, and cloud storage targets using named configurations called catalogs.

## Architecture
The backend follows a Hexagonal (Ports and Adapters) architecture:
- **Core Engine:** Contains business logic (`SyncEngine` with `Scan` and `Execute` methods, supporting `DryRun` and `OnProgress` callbacks).
- **Ports:** Interface definitions.
- **Adapters:**
  - `LocalDiskAdapter` (`internal/adapter/storage`)
  - `StateAdapter` and `LogAdapter` using SQLite (`internal/adapter/sqlite`)
  - `KeyringStore` using `github.com/zalando/go-keyring` (`internal/adapter/secret`)

## Current Status & Recent Updates
- **State Persistence:** 
  - Fixed mapping state persistence and SQLite updates.
  - Implemented persistence for the selected catalog using the SQLite backend (`ui.lastSelectedCatalogId` setting) to automatically restore the previously selected catalog on restart.
- **Database Schema:** 
  - Extended DB schema and Mapping entities with a `name` column via a SQL migration.
  - Updated the `filter_rule` table to support a `catalog_id` foreign key.
- **UI Improvements:**
  - Replaced native browser dialogs (alerts/confirms) with custom `ConfirmModal.svelte` and `AlertModal.svelte` dark-themed components.
  - Promisified dialog state in `App.svelte` and globally replaced `confirm()` and `alert()` calls.
  - Updated child modals (`CatalogModal`, `MappingModal`, `SettingsModal`) to bubble `dispatch('error')` events to `App.svelte` for a unified error UI.
  - Simplified the Top Bar by grouping the Catalog Dropdown with a "Catalog Settings" gear icon, and moved the "Delete Catalog" action to a red-tinted button inside the footer of `CatalogModal.svelte`.
  - Refined the `App.svelte` Mapping Card UI to display a clean summary with `name` and storage types (e.g., `Local Disk -> Local Disk`) instead of raw paths.
  - Addressed a blank modal rendering issue by fixing a Svelte 3 reactivity race condition in `MappingModal.svelte` and `CatalogModal.svelte` where adding a filter (`addFilter`) would instantly wipe out the UI.
  - Migrated "Global Excludes" from a simple text area in Settings to a full-fledged "Global Catalog Filters" builder in the Catalog Modal.
- **Backend & Sync Engine:**
  - Updated `StateAdapter` and Sync Engine logic to merge Catalog-level filters and Mapping-level filters during a scan.

## Development

To run in live development mode with the native desktop wrapper, use `task dev:desktop`.
To run the browser-only UI server for fast frontend prototyping, use `task dev:ui`.

## Testing
The project uses `Task` (via `Taskfile.yml`) instead of Make for task running.

- Backend tests (mocking DBs in memory, temp dirs for local storage): `task test:backend`
- Frontend tests (Vitest and Svelte Testing Library): `task test:ui`
- Run all tests: `task test`

## Building

To build a redistributable, production mode package, use `task build`.
To build just the backend binary without GUI packaging, use `task build:backend`.
