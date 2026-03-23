# Implementation Phases

Each phase produces a working, testable increment of the application. Phases are designed to be sequential — each builds on the last.

---

## Status Key

| Symbol | Meaning     |
| ------ | ----------- |
| `[ ]`  | Not started |
| `[~]`  | In progress |
| `[x]`  | Complete    |

---

## Phase 1 — Foundation

**Goal:** Project skeleton, tooling, and core data layer are in place.

- [ ] Initialize Go + Wails project (set `"main": "./cmd/synchronizer"` in `wails.json`)
- [ ] Define `StoragePort`, `StatePort`, and `LogPort` interfaces
- [ ] Implement SQLite adapter for state and logs
- [ ] Create SQLite schema migrations (catalog, sync_pair, filter_rule, file_state, sync_log, sync_log_entry)
- [ ] Implement `CatalogManager` (CRUD for catalogs, pairs, and filter rules)
- [ ] Unit tests for catalog manager with in-memory SQLite

---

## Phase 2 — Sync Engine (Local Only)

**Goal:** Core sync logic works for local-to-local sync.

- [ ] Implement `LocalAdapter` (list, copy, delete files)
- [ ] Implement `CompareEngine` (size, modified date, checksum strategies)
- [ ] Implement `FilterEngine` (glob pattern matching via `**` syntax for paths, folder names, and filenames)
- [ ] Implement global exclude list evaluation (applied before catalog-level filters)
- [ ] Implement `SyncEngine` (preview generation and execution for local pairs)
- [ ] One-way sync (source → dest) with deletes
- [ ] One-way sync (dest → source) with deletes
- [ ] Unit tests for compare engine
- [ ] Integration tests for sync engine with real temp directories

---

## Phase 3 — Conflict Detection

**Goal:** Two-way sync with conflict detection is fully functional.

- [ ] Implement two-way sync mode in `SyncEngine`
- [ ] Implement `ConflictDetector` using `file_state` records
- [ ] Persist file state after each successful sync
- [ ] Surface conflicts in preview result (with resolution options: keep source / keep dest / skip)
- [ ] Integration tests covering conflict scenarios

---

## Phase 4 — UI (Desktop)

**Goal:** Full desktop UI wired to the backend via Wails.

- [ ] Scaffold Wails frontend in `web/` (HTML/JS/CSS)
- [ ] Catalog List screen
- [ ] Settings — Global Excludes screen
- [ ] Create / Edit Catalog screen
- [ ] Catalog Detail screen
- [ ] Preview Results screen (with filter tabs)
- [ ] Sync Progress screen (live progress from backend)
- [ ] Sync Summary screen
- [ ] Sync Log Viewer screen
- [ ] End-to-end test: create catalog → preview → sync → view log

---

## Phase 5 — External and Network Drive Support

**Goal:** Sync to/from external drives and network shares works.

- [ ] Validate that `LocalAdapter` handles external and UNC/mounted network paths
- [ ] Add drive enumeration / path picker in UI for these target types
- [ ] Manual smoke test with a real external drive

---

## Phase 6 — Cloud Storage Adapters

**Goal:** Each cloud target is implemented and testable.

- [ ] Implement `S3Adapter` (list, copy, delete via AWS SDK)
- [ ] Implement `GoogleDriveAdapter`
- [ ] Implement `DropboxAdapter`
- [ ] Credential configuration UI (per destination in catalog setup)
- [ ] Validation at catalog-save time: required credentials must be present
- [ ] Integration tests with mocked cloud SDK clients

---

## Future Phase — Scheduling

**Goal:** Catalogs can be run automatically on a schedule.

- [ ] Design scheduling model (interval, cron, or both)
- [ ] Implement scheduler in Go (background goroutine or OS scheduler integration)
- [ ] Add scheduling configuration to catalog UI
- [ ] Run scheduled syncs without requiring UI to be visible

---

## Milestones

```mermaid
gantt
    title File Synchronizer — Milestones
    dateFormat  YYYY-MM-DD
    section Foundation
    Phase 1 — Foundation          :p1, 2026-03-17, 14d
    section Sync Engine
    Phase 2 — Local Sync          :p2, after p1, 14d
    Phase 3 — Conflict Detection  :p3, after p2, 7d
    section UI
    Phase 4 — Desktop UI          :p4, after p3, 21d
    section Storage
    Phase 5 — External Drives     :p5, after p4, 7d
    Phase 6 — Cloud Adapters      :p6, after p5, 21d
```
