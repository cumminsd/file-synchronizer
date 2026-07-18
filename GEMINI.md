# File Synchronizer — Claude Instructions

## Project Overview

File Synchronizer is a cross-platform desktop application built with **Go** (backend) and **Wails** (frontend). It synchronizes files across local, external, network, and cloud storage targets using named configurations called **catalogs**.

See [`plan/`](plan/) for full architecture, feature specs, data model, and implementation phases.

## Architecture

The backend follows a **ports and adapters** (hexagonal) architecture:

- **Core** (`SyncEngine`, `CompareEngine`, `FilterEngine`, `ConflictDetector`, `CatalogManager`) contains all business logic and depends only on interfaces
- **Ports** (`StoragePort`, `StatePort`, `LogPort`) are interfaces defined in the core
- **Adapters** (`LocalAdapter`, `S3Adapter`, etc.) implement the ports and are injected at startup

See [`plan/architecture.md`](plan/architecture.md) for component and sequence diagrams.

## Key Rules for This Project

### Dependency Injection

- Core logic must never branch on environment or implementation type
- All adapters are injected at the composition root (bootstrap/main)
- Tests inject fakes — no `os.Getenv("ENV") == "test"` branches in business logic

### Fail Fast

- All required configuration (cloud credentials, DB path, etc.) must be validated at startup
- No silent fallbacks, no in-memory modes, no defaults for required values

### Storage Ports

When adding a new storage target, implement the `StoragePort` interface — do not modify the `SyncEngine`.

### SQLite

- Schema changes must be done via versioned migrations
- Never write raw SQL outside of adapter files
- State and logs live in the same `app.db` file

### No Scheduled Sync (Yet)

Scheduling is a planned future feature. Do not design current code around it or add extension points for it.

## File Structure (Target)

Follows standard Go project layout. All application code lives under `internal/` (unexportable by design — this is a single binary, not a library). The Wails v2 frontend (Svelte + Vite) lives in `web/`.

```
/
├── cmd/
│   └── synchronizer/
│       └── main.go              # Entry point, composition root
├── go.mod
├── go.sum
├── wails.json                   # Wails build config — set "main": "./cmd/synchronizer"
├── Taskfile.yml                 # Task runner configuration (replaces Make)
├── internal/
│   ├── catalog/                 # Catalog management
│   ├── engine/                  # Core logic (SyncEngine)
│   ├── port/                    # Interface definitions (StoragePort, StatePort, LogPort, SecretPort)
│   └── adapter/
│       ├── storage/             # Storage adapters (LocalDiskAdapter)
│       ├── sqlite/              # SQLite state and log adapters
│       └── secret/              # Keyring secret storage (KeyringStore)
├── web/                         # Wails frontend (Svelte + Vite)
├── plan/                        # Project plan documents
└── CLAUDE.md
```

## Testing

- Every change ships with tests: **unit**, **integration**, or **performance** (see [`plan/testing.md`](plan/testing.md))
- Unit tests use injected fakes for all ports
- Backend tests run with `task test:backend` (mocking DBs in memory, temp dirs for local storage)
- Frontend tests use Vitest and Svelte Testing Library (`task test:ui`)
- All tests combined via `task test`
- Integration tests for `SyncEngine` use real temp directories (no mocking the filesystem)
- Cloud adapter tests use mocked SDK clients
- Performance tests (benchmarks + large-fixture tests) validate the large-scale goals; build-tagged and run outside PR CI
- CI gates core-package coverage (~80%) and reports the rest; tests run with `-race` (see [`plan/ci-cd.md`](plan/ci-cd.md))
- No test-only branches in production code — wire dependencies explicitly in test setup
- **BEFORE COMMITTING CODE**, you MUST run `task lint` and `task test` to ensure you are validating against the exact same CI pipeline as GitHub Actions.

## Plans and Diagrams

- Store plans in the `plan/` folder, not in Claude's internal memory
- Use Mermaid for all architecture and flow diagrams
- Update `plan/phases.md` as work progresses (mark items complete with `[x]`)

## Recent Accomplishments
- Replaced native browser dialogs with custom `ConfirmModal.svelte` and `AlertModal.svelte` dark-themed components, promisifying dialog state in `App.svelte`.
- Updated child modals to use Svelte `dispatch('error')` events, bubbling up to `App.svelte` for a unified error UI.
- Simplified the Top Bar by grouping the Catalog Dropdown with a "Catalog Settings" gear icon, and moved the "Delete Catalog" action to the footer of `CatalogModal.svelte`.
- Implemented persistence for the selected catalog using the SQLite backend (`ui.lastSelectedCatalogId` setting) so the app automatically restores the previously selected catalog on restart.
- Fixed mapping state persistence issues.
- Fixed Svelte 3 reactivity race conditions causing blank modal renders in `MappingModal.svelte` and `CatalogModal.svelte` when adding filters.
- Extended the SQLite DB schema and mapping entities to include a `name` column using SQL migrations, and updated the `filter_rule` table to support a `catalog_id` foreign key.
- Refined the `App.svelte` UI to show mapping cards with a clean summary containing the `name` and storage types instead of raw paths.
- Migrated "Global Excludes" to a "Catalog-level Filters" builder in the Catalog Modal.
- Updated the backend `StateAdapter` and Sync Engine logic to merge Catalog-level filters and Mapping-level filters during a scan.
- Wrote comprehensive unit tests for `internal/engine/filter_test.go` and `internal/engine/sync_test.go` to cover directory exclusions, pattern matching, and ensuring delete actions always precede copy actions.
- Drastically increased test coverage for the SQLite `StateAdapter` (CRUD operations) and `LocalDiskAdapter`. Total backend test coverage is now at 72.5%.
- Designed and integrated `web/src/HelpModal.svelte`, a clean UI modal explaining the basic workflow, filters, and sync modes. Added a Help button to the Top Bar.
