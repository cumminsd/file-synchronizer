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
├── internal/
│   ├── catalog/                 # Catalog management (CatalogManager)
│   ├── sync/                    # SyncEngine, CompareEngine, FilterEngine, ConflictDetector
│   ├── port/                    # Interface definitions (StoragePort, StatePort, LogPort)
│   └── adapter/
│       ├── local/               # Local / external / network filesystem adapter
│       ├── s3/                  # AWS S3 adapter
│       ├── gdrive/              # Google Drive adapter
│       ├── dropbox/             # Dropbox adapter
│       └── sqlite/              # SQLite state and log adapters
├── web/                         # Wails frontend (Svelte + Vite)
├── plan/                        # Project plan documents
└── CLAUDE.md
```

## Testing

- Every change ships with tests: **unit**, **integration**, or **performance** (see [`plan/testing.md`](plan/testing.md))
- Unit tests use injected fakes for all ports
- Integration tests for `SyncEngine` use real temp directories (no mocking the filesystem)
- Cloud adapter tests use mocked SDK clients
- Performance tests (benchmarks + large-fixture tests) validate the large-scale goals; build-tagged and run outside PR CI
- CI gates core-package coverage (~80%) and reports the rest; tests run with `-race` (see [`plan/ci-cd.md`](plan/ci-cd.md))
- No test-only branches in production code — wire dependencies explicitly in test setup

## Plans and Diagrams

- Store plans in the `plan/` folder, not in Claude's internal memory
- Use Mermaid for all architecture and flow diagrams
- Update `plan/phases.md` as work progresses (mark items complete with `[x]`)
