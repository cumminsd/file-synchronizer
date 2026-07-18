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

## Cross-Cutting (every phase)

These are not phases — they run throughout and are listed here so they are not forgotten:

- **Testing:** every change ships with unit / integration / performance tests per
  [`testing.md`](testing.md). Each phase below lists its own test tasks.
- **CI:** the GitHub Actions continuous workflow (lint + `-race` tests + core-coverage gate)
  is stood up in Phase 1 and runs on every PR thereafter (see [`ci-cd.md`](ci-cd.md)).

---

## Phase 1 — Foundation

**Goal:** Project skeleton, tooling, and core data layer are in place.

- [x] Initialize Go + Wails project (set `"main": "./cmd/synchronizer"` in `wails.json`)
- [x] Define `StoragePort`, `StatePort`, and `LogPort` interfaces
- [x] Define `SecretStore` port; implement OS-keychain adapter (macOS Keychain, Windows Credential Manager, Linux Secret Service) injected at composition root (C4)
- [x] Implement SQLite adapter for state and logs
- [x] Enable SQLite WAL mode on database open (S8)
- [x] Create `schema_migrations` table; implement forward-only, numbered migration runner that runs at startup before the app serves any request — migration failure is fatal (M1)
- [x] Resolve and inject `app.db` path from per-OS application-data directory at the composition root; tests pass a temp path (M1)
- [x] Create SQLite schema migrations (catalog, mapping, filter_rule, file_state, sync_log, sync_log_entry)
  - [x] Mapping table includes `name` column (added via SQL migration)
  - [x] `file_state` includes `mapping_id` FK; uniqueness key is `(mapping_id, side, relative_path)` (C1)
  - [x] `sync_log_entry` includes `mapping_id` FK (C1)
  - [x] `sync_log.files_errored INTEGER NOT NULL DEFAULT 0`; `sync_log.status` enum: `completed` | `completed_with_errors` | `stopped` | `errored` (C2)
  - [x] `sync_log_entry.action` includes `error` value; `detail` column carries error message + context (C2)
  - [x] Single `filter_rule` table for both mapping filters and catalog-level filters (R3): `mapping_id` FK **nullable**, `catalog_id` FK **nullable**, `mode` (`include`|`exclude`), `pattern`, `kind` (`dir_anywhere`|`glob`|`anchored_path`), `description`, `enabled`, `sort_order`
  - [ ] Seed default catalog-level excludes on first launch as `filter_rule` rows with `catalog_id` set (`**/.DS_Store`, `**/Thumbs.db`, `**/.git/**`, `**/.Trash/**`, `**/desktop.ini`) (R3)
  - [x] `catalog.case_sensitivity` column: `sensitive` | `insensitive`, default `sensitive` (S6)
  - [x] `mapping.comparison_strategy` column: `size_and_date` | `checksum` (R2, R4)
  - [x] `preview_item` staging table keyed by `preview_id` (S1)
- [x] Implement `CatalogManager` (CRUD for catalogs, mappings, and filter rules)
- [x] Implement operational logger (rotating file in app-data dir, default level `info`) separate from `LogPort` — the two concerns must not be conflated (M2)
- [x] Acquire single-instance lock at startup (lockfile or OS primitive); second launch focuses the existing window and exits (M5)
- [x] Unit tests for catalog manager with in-memory SQLite
- [x] Set up GitHub Actions **continuous workflow**: `golangci-lint` + `go vet` + `go test -race`; coverage report gating core packages (~80%), reporting elsewhere (R11, R12 — see `ci-cd.md`, `testing.md`)

---

## Phase 2 — Sync Engine (Local Only)

**Goal:** Core sync logic works for local-to-local sync.

- [x] Adopt `bmatcuk/doublestar` as the glob library for `**` support; pin version in `go.mod` (S6)
- [x] Implement `LocalAdapter` (list, copy, delete files)
  - [x] `StoragePort.Walk` accepts a `ShouldDescend(relDir string) bool` predicate for directory pruning; local adapter issues `filepath.SkipDir` when predicate returns false (S6)
  - [x] Atomic write: write to `name.ext.fs-tmp`, fsync, then rename over the target path — never leave a partial file at the final path (S5)
  - [x] Normalize all `relative_path` values to NFC before use in matching and state keys (S7)
  - [x] Skip symlinks: log as skipped, do not follow (S7)
- [x] Implement `CompareEngine` (two strategies: `size_and_date` — differs if size OR mtime differ; `checksum`) (R4)
  - [x] Mtime comparisons use UTC with a 2-second tolerance window to cover FAT granularity; times within tolerance are treated as equal (S3)
  - [x] `file_state` stores `size_bytes` and `last_modified` always; stores `checksum` only when the mapping's strategy is `checksum` (or a server hash is freely available) (S4)
- [x] Implement `FilterEngine`
  - [x] Build predicates **per mapping** from `filter_rule` queries: catalog-level rows (`catalog_id` match) + that mapping's rows (`mapping_id` match) (S6, R3)
  - [x] At mapping start, build: a set of `dir_anywhere` directory names (O(1) lookup), a set of `anchored_path` relative paths (O(1) lookup), and a compiled list of `glob` patterns (S6)
  - [x] Expose `ShouldDescend` predicate from the two prunable sets, passed into `StoragePort.Walk` (S6)
  - [ ] Honor `catalog.case_sensitivity`; use case-folded set keys when `insensitive` (S6)
  - [ ] Filters scope deletes: any file out of scope is invisible to delete logic and never deleted (C5)
- [x] Implement catalog-level filter evaluation (merged with mapping-level filters)
- [x] Implement `SyncEngine` (preview generation and execution for local mappings)
  - [x] `RunPreview` persists results to the `preview_item` staging table, keyed by a `preview_id` (S1)
	- [ ] `ExecuteSync(ctx, previewId)` streams items from `preview_item` rather than receiving an in-memory diff object (S1)
	- [x] During file copies, wrap IO streams with `io.TeeReader` (or similar `ProgressReader`) to emit chunk-level progress updates for smooth UI rendering during large files
	- [x] At execute time, re-stat each file (size + mtime) before acting; skip/re-evaluate if changed since preview; record `revalidated`/`skipped_changed` in the log (S2)
	- [x] Per-file error handling: wrap each file op; on failure record an `error` log entry with context, increment `files_errored`, and proceed to the next file — never silently skip (C2)
	- [x] A run with `files_errored > 0` ends with status `completed_with_errors` (C2)
	- [x] State-driven deletes: a file is deleted on the destination only if a `file_state` record shows it existed at the last sync and is now absent from the authoritative side; extra destination files on first sync are reported as "destination-only" and left untouched (C5)
	- [x] Deletion safety threshold: when a run would delete more than the configured percentage (default 25%) of the destination's in-scope files, require explicit extra confirmation before proceeding (C5)
	- [x] Multi-mapping loop: a catalog sync runs its `mapping` rows sequentially; preview and summary aggregate totals across mappings; `ctx` cancel halts at the next file boundary regardless of which mapping is active (C1)
- [x] One-way sync (source → dest) with deletes
- [x] One-way sync (dest → source) with deletes
- [x] Unit tests for compare engine
- [x] Integration tests for sync engine with real temp directories
- [ ] Performance tests (build-tagged): large temp-tree fixtures asserting bounded memory and acceptable scan/sync throughput per §10 (R11 — see `testing.md`)

---

## Phase 3 — Conflict Detection

**Goal:** Two-way sync with conflict detection is fully functional.

- [x] Implement two-way sync mode in `SyncEngine`
- [x] Implement `ConflictDetector` using `file_state` records
  - [x] "Changed since last sync" is evaluated using the same signal as the mapping's comparison strategy (`size_and_date` → size + mtime; `checksum` → stored hash) for consistency between compare and conflict logic (S4)
  - [x] For "newer wins": compare mtimes in UTC with 2-second tolerance; treat within-tolerance as equal; when both sides changed and times are within tolerance, flag as conflict — do not guess (S3)
  - [x] If an endpoint's mtime is unreliable (e.g. S3 upload-time), fall back to the negotiated hash per C3; document that "newer wins" is unavailable for that endpoint (S3)
- [x] Persist file state after each successful sync
- [x] Surface conflicts in preview result (with resolution options: keep source / keep dest / skip)
- [x] Integration tests covering conflict scenarios

---

## Phase 4 — UI (Desktop)

**Goal:** Full desktop UI wired to the backend via Wails.

- [x] Scaffold Wails v2 frontend in `web/` with **Svelte + Vite** (R7)
  - [x] Add TanStack Virtual (Svelte adapter) for the 10k+ row scan list and log viewer (R7)
  - [x] Dark/light theming via CSS custom properties + `prefers-color-scheme`, persisted (R7)
  - [x] Thin view layer: call Wails-bound Go methods + render events; no business logic in the UI (R7)
  - [x] Custom dark-themed `ConfirmModal.svelte` and `AlertModal.svelte` components replacing native browser dialogs, with unified error bubbling.
  - [x] Add Lucide (`lucide-svelte`) icon set; define status + action icon mapping (icon + color, never color alone) (R9)
- [x] OS application icon: author `build/appicon.png` (1024²); verify Wails generates `.icns` / `.ico` / Linux PNG variants (R9)
- [x] Run Workspace (the single main view; opens to the last-used catalog persisted via backend; empty state auto-opens the New Catalog modal)
  - [x] Top bar: catalog selector (grouped with "Catalog Settings" gear), [Settings], [History], [+ New Catalog], theme toggle
  - [~] Left column: catalog's mappings with per-run include/exclude checkboxes (remembered per catalog), summary line, edit pencil, [+ Add Mapping]
    - [x] Mapping Card UI displays clean summary with `name` and storage types (`Local Disk -> Local Disk`) instead of raw paths.
  - [x] [Scan] disabled while a sync is running (one active sync at a time) (S8)
- [x] Scan Results (editable change list, replaces the main area after a scan)
  - [x] Filters: default **Changes**; categories All (incl. unchanged) / New / Modified / Deleted / Conflicts / Ignored; per-mapping grouping; virtual scrolling (10k+ rows) (R10)
  - [x] Path/filename search box, composes with the category filter (R10)
  - [x] Persist every **in-scope** file (incl. `no_change`) to `preview_item` so "All (incl. unchanged)" can list unchanged; excluded files never stored; disk-backed + paginated (R10)
  - [x] Per-row status icon + action/direction icon (Lucide); deviation marker (⚑) (R9)
  - [x] Editable per-row ACTION control: `-> Dest` / `<- Source` / `Delete` / `Ignore`; `sync_mode` sets defaults; deviating rows flagged (R6)
  - [x] Inline conflict resolution via the ACTION control; `Sync` blocked until all conflicts resolved or ignored (R6)
  - [x] Multi-select + bulk-apply one action to selected rows (R6)
  - [ ] Distinguishes "will delete (had prior state)" from "destination-only (never synced)" (C5)
- [x] Edit Catalog modal (name, description, sync mode, case sensitivity `sensitive`/`insensitive`) (S6)
  - [x] Includes a full-fledged "Catalog-level Filters" builder
  - [x] Includes "Delete Catalog" action button in the footer
- [~] Edit Mapping / New Mapping modal
  - [x] Modals reliably render without blank state (fixed Svelte 3 reactivity race condition in `MappingModal.svelte`)
  - [x] Mapping state persistence issues resolved
  - [x] Endpoints (source/destination type + path + Browse picker)
  - [x] Comparison-strategy selector (`Size & Date` / `Checksum`); S3 size-only notice surfaced inline (R2, R4)
  - [x] Per-mapping filters: Excludes + optional Includes (empty = include all) (S6, R5)
  - [x] Exclude/Include type selector: "a folder" (`dir_anywhere`), "by file pattern" (`glob`), "a specific file or path" (`anchored_path`) (S6)
- [x] Settings modal
  - [x] Catalog-level excludes migrated from here to a full-fledged "Catalog-level Filters" builder in the Catalog Modal (S6, R3, R5)
  - [x] Sync log retention value (default keep-last-50 per catalog) (M3)
  - [x] Appearance: dark / light / system theme (R7)
- [x] Deletion-safety confirm modal: shown when the run would delete more than the configured threshold; shows count and percentage (e.g. "This will delete 4,120 of 5,300 destination files (78%)") (C5)
- [x] Progress modal (live from backend): overall bar; per-category remaining (copy/delete); bytes remaining; live errors counter; current file; [Stop] -> Stopping state (S5, C2)
- [x] Summary modal: files copied / deleted / ignored / conflicts resolved / errors; duration; [View Log] [Done] -> workspace clears (C2, R6)
  - [x] Display real `files_errored` count; link to failed `sync_log_entry` rows (C2)
  - [x] Show `completed_with_errors` status distinctly from `completed` (C2)
- [x] History modal: list of past runs per catalog (timestamp, status, counts) -> opens Log Viewer
- [x] Log Viewer modal: timestamped entries (Time / Action / File Path), virtual scrolling; conflict rows marked (`was_conflict`) (R6)
- [x] Help modal: reachable from the top bar; works offline; explains filters and basic app behavior.
- [ ] End-to-end smoke test: create catalog → scan → adjust actions → sync → view summary & log (R11)

---

## Phase 5 — External and Network Drive Support

**Goal:** Sync to/from external drives and network shares works.

- [ ] Validate that `LocalAdapter` handles external and UNC/mounted network paths
- [ ] Add drive enumeration / path picker in UI for these target types
- [ ] Manual smoke test with a real external drive

---

## Phase 6 — Cloud Storage Adapters

**Goal:** Each cloud target is implemented and testable.

- [ ] Extend `StoragePort` with `CompareCapabilities` descriptor (`ModifiedTime bool`, `ContentHash bool`, `HashAlgorithm string`); validate each mapping's chosen comparison strategy against that mapping's endpoints at catalog-save time. For a `size_and_date` mapping on S3, surface that the date half is unreliable — compare by size only or prompt for `checksum` (no silent trust) (C3, R4)
- [ ] Implement `S3Adapter` (list, copy, delete via AWS SDK)
  - [ ] Account for S3 eventual consistency: do not cache listing aggressively; re-list rather than assume read-after-write (M4)
  - [ ] Multipart upload: abort incomplete uploads on failure or stop; never leave a partial object at the final key (S5)
  - [ ] `CompareCapabilities`: `ModifiedTime: false` (S3 `LastModified` is upload time only); implement download-and-hash fallback for checksum strategy (C3)
- [x] Implement `GoogleDriveAdapter`
  - [x] Cloud folder picker: after credentials/OAuth, user browses provider in-app and picks a folder; store the Drive folder ID as the stable identifier in `mapping` paths (M4)
  - [x] `CompareCapabilities`: `ContentHash: true`, `HashAlgorithm: "md5"` (C3)
- [x] Implement `DropboxAdapter`
  - [x] Cloud folder picker: store Dropbox stable path as identifier (M4)
  - [x] `CompareCapabilities`: `ContentHash: true`, `HashAlgorithm: "dropbox-content-hash"` (C3)
- [x] Checksum comparison logic: if both sides expose the same server-side algorithm, compare directly; otherwise read content and compute SHA-256 on both sides; short-circuit if sizes differ (C3)
- [x] Credential configuration UI (per destination in catalog setup)
- [ ] Future Authentication enhancements:
  - [ ] Google Drive & Dropbox: Implement a "Loopback IP" OAuth 2.0 flow. Spin up a local ephemeral server, open the browser for consent, and exchange the callback code for tokens.
  - [ ] AWS S3: Support AWS SSO (IAM Identity Center) by reading local AWS profiles generated by `aws sso login`, or implementing the OAuth Device Authorization Grant flow.
- [ ] Validation at catalog-save time: required credentials must be present
- [ ] Integration tests with mocked cloud SDK clients

---

## Phase 7 — Release & Distribution

**Goal:** Reproducible, distributable builds for all three platforms, with a clear path to signed releases.

- [x] GitHub Actions **release workflow** on tag `vX.Y.Z`: build matrix on `ubuntu`/`macos`/`windows` runners via `wails build` (R12 — see `ci-cd.md`)
- [x] Produce platform deliverables (macOS `.app`/`.dmg`, Windows `.exe`/installer, Linux binary/AppImage/tar); embed version + commit via `-ldflags`
- [x] Generate `SHA256SUMS` across artifacts and publish a GitHub Release with artifacts + checksums (R12)
- [ ] **Performance CI job** (scheduled/manual) running the `perf`-tagged tests/benchmarks (R11)
- [ ] Finalize embedded user documentation content (Help modal); verify export/download (R13)
- [ ] Document the "unidentified developer / SmartScreen" warnings and checksum verification for unsigned builds (R14)
- [ ] **Code signing (deferred until certs procured) (R14):**
  - [ ] macOS: Developer ID Application signing + `notarytool` notarization + staple
  - [ ] Windows: Authenticode signing (`signtool`); pursue an EV cert for SmartScreen reputation
  - [ ] Linux: GPG-sign `SHA256SUMS` (and/or sign packages)
  - [ ] Store all signing/notarization credentials as encrypted GitHub Actions secrets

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
    section Release
    Phase 7 — Release & Signing   :p7, after p6, 10d
```
