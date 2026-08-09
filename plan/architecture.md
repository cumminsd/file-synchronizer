# Architecture

## Technology Stack

| Layer          | Technology                        | Reason                                                       |
| -------------- | --------------------------------- | ------------------------------------------------------------ |
| Backend        | Go                                | Performance, cross-platform, strong stdlib for file I/O      |
| Desktop shell  | Wails v2                          | Native webview shell over the Go binary, no Electron overhead |
| Frontend       | Svelte + Vite                     | Compiles to small vanilla JS (no VDOM runtime); minimal, readable, reactive — fits a thin webview view layer (R7) |
| Large lists    | TanStack Virtual (Svelte adapter) | Virtualized rendering for the 10k+ row scan list and log viewer |
| Theming        | CSS custom properties             | Dark/light via variables + `prefers-color-scheme`; no CSS-in-JS |
| Icons (in-app)  | Lucide (`lucide-svelte`)          | Tree-shakeable inline SVGs for status/action indicators and controls (R9) |
| App icon (OS)   | Single `build/appicon.png` (1024²) | Wails generates platform variants (`.icns`/`.ico`/PNG) at build time (R9) |
| User docs       | Markdown via Go `//go:embed`      | Bundled in the binary, rendered in the Help modal, works offline; exportable (R13) |
| Database       | SQLite (WAL mode)                 | Embedded, zero-config, suitable for local state and logs     |
| Cloud Adapters | Cloud SDKs (AWS, GDrive, Dropbox) | Official SDKs for each provider                              |

The frontend stays a **thin view layer**: it calls Wails-bound Go methods (`RunScan`, `ExecuteSync`, `StopSync`, `SaveCatalog`, …) and renders Go events (live progress). All business logic lives in the Go core behind the ports, so the UI is replaceable without touching logic. State is held in Svelte's built-in reactivity/stores — no separate state-management library (YAGNI).

---

## High-Level Component Diagram

```mermaid
graph TD
    UI["Frontend (Wails / HTML)"]
    AppCore["App Core (Go)"]
    CatalogMgr["Catalog Manager"]
    SyncEngine["Sync Engine"]
    CompareEngine["Comparison Engine"]
    FilterEngine["Filter Engine"]
    ConflictDetector["Conflict Detector"]
    StateDB["State Database (SQLite)"]
    LogStore["Log Store (SQLite)"]
    AdapterLocal["Local / Network Adapter"]
    AdapterExternal["External Drive Adapter"]
    AdapterCloud["Cloud Adapter"]
    SecretStore["Secret Store (OS Keychain)"]

    UI --> AppCore
    AppCore --> CatalogMgr
    AppCore --> SyncEngine
    SyncEngine --> CompareEngine
    SyncEngine --> FilterEngine
    SyncEngine --> ConflictDetector
    ConflictDetector --> StateDB
    SyncEngine --> LogStore
    SyncEngine --> AdapterLocal
    SyncEngine --> AdapterExternal
    SyncEngine --> AdapterCloud
    CatalogMgr --> StateDB
    CatalogMgr --> SecretStore
    AdapterCloud --> SecretStore
```

---

## Sync Flow

A catalog sync runs each `mapping` **sequentially** as an independent sub-sync. The preview and execution summaries aggregate totals across all mappings; each file row is attributed to its specific mapping via `mapping_id`. A `ctx` cancel halts at the next file boundary regardless of which mapping is active; the summary reports which mappings completed.

```mermaid
sequenceDiagram
    participant User
    participant UI
    participant SyncEngine
    participant CompareEngine
    participant FilterEngine
    participant ConflictDetector
    participant Adapter
    participant StateDB
    participant LogStore

    User->>UI: Select catalog and trigger sync preview
    UI->>SyncEngine: RunPreview(ctx, catalog)
    loop For each mapping in catalog (sequential)
        SyncEngine->>FilterEngine: BuildPredicates(catalogExcludes, mapping.rules, catalog.case_sensitivity)
        FilterEngine-->>SyncEngine: ShouldDescend predicate + compiled globs
        SyncEngine->>Adapter: Walk(source, ShouldDescend)
        SyncEngine->>Adapter: Walk(destination, ShouldDescend)
        Note over SyncEngine,Adapter: Entries stream - no full in-memory listing
        SyncEngine->>CompareEngine: NegotiateStrategy(sourceCapabilities, destCapabilities, mapping.comparison_strategy)
        CompareEngine-->>SyncEngine: Resolved comparison algorithm
        SyncEngine->>CompareEngine: Compare(sourceEntries, destEntries, strategy)
        CompareEngine-->>SyncEngine: DiffResult (streamed)
        SyncEngine->>ConflictDetector: DetectConflicts(DiffResult, StateDB)
        ConflictDetector-->>SyncEngine: ConflictReport
        SyncEngine->>StateDB: PersistPreviewItems(mapping_id, diffs) returns preview_id
    end
    SyncEngine-->>UI: preview_id (aggregated totals across mappings)
    User->>UI: Browse preview (paginated from staging table)
    User->>UI: Confirm sync
    UI->>SyncEngine: ExecuteSync(ctx, previewId)
    loop For each mapping (sequential, streaming from preview staging table)
        loop For each file operation
            SyncEngine->>SyncEngine: Check ctx.Done() before starting file
            alt Stop requested
                SyncEngine-->>UI: Stopped (partial SyncResult - reports completed mappings)
            else Continue
                SyncEngine->>Adapter: Re-stat file (size + mtime re-validation)
                Note over SyncEngine,Adapter: Re-hash only if size/mtime changed (checksum mode)
                SyncEngine->>Adapter: CopyFile / DeleteFile (write-temp + fsync + rename, abort dangling multipart on failure)
                SyncEngine->>StateDB: UpdateFileState(mapping_id, side, relative_path)
                SyncEngine->>LogStore: WriteLog(mapping_id, action, detail)
                SyncEngine-->>UI: Progress update
            end
        end
    end
    SyncEngine-->>UI: Completion (SyncResult: completed or completed_with_errors or stopped)
    User->>UI: Click Stop (any time during sync)
    UI->>SyncEngine: StopSync() - cancels ctx
    Note over SyncEngine: Finishes current file, then exits loop
```

> `RunPreview` persists diff rows to the `preview_item` staging table keyed by `preview_id`; it does not return a large in-memory object. `ExecuteSync(ctx, previewId)` streams items from that table, keeping peak memory bounded regardless of catalog size.

> `ExecuteSync` re-stats each file (size + mtime) just before acting. Under checksum mode, a full re-hash is performed only when size or mtime changed since preview. Deviations are recorded as `revalidated` or `skipped_changed` entries in the log.

> `ExecuteSync` accepts a `context.Context`. Between each file operation the engine checks `ctx.Done()`. If cancelled, it records a `stopped` result and returns — never mid-copy.

> **Adapter write contract (S5):** local/external/network targets use write-to-temp + `fsync` + atomic rename — never writing to the final destination path until the file is fully written. Cloud adapters use the SDK's multipart/atomic-commit semantics and abort incomplete uploads on failure or stop. A partially written file must never remain at a destination's final path.

---

## Dependency Structure

```mermaid
graph LR
    subgraph Core
        SyncEngine
        CompareEngine
        FilterEngine
        ConflictDetector
        CatalogMgr
    end

    subgraph Ports
        StoragePort["StoragePort (interface)"]
        StatePort["StatePort (interface)"]
        LogPort["LogPort (interface)"]
        SecretStorePort["SecretStore (interface)"]
    end

    subgraph Adapters
        LocalAdapter
        CloudAdapter
        SQLiteStateAdapter
        SQLiteLogAdapter
        OSKeychainAdapter["OS Keychain Adapter"]
    end

    SyncEngine --> StoragePort
    SyncEngine --> StatePort
    SyncEngine --> LogPort
    CatalogMgr --> SecretStorePort
    CloudAdapter --> SecretStorePort
    StoragePort --> LocalAdapter
    StoragePort --> CloudAdapter
    StatePort --> SQLiteStateAdapter
    LogPort --> SQLiteLogAdapter
    SecretStorePort --> OSKeychainAdapter
```

> The core sync engine depends only on interfaces (ports). Adapters are injected at startup. This makes the engine independently testable without a real filesystem or database.

---

## StoragePort: Capabilities and Walk

Every `StoragePort` implementation exposes a `CompareCapabilities` descriptor and a `Walk` method accepting a traversal predicate:

```go
// CompareCapabilities describes what comparison signals a storage target can provide.
// Size is always available and is not listed here.
type CompareCapabilities struct {
    ModifiedTime  bool   // false for S3 (stores upload time, not original mtime)
    ContentHash   bool   // true when a server-side hash is available without download
    HashAlgorithm string // "sha256" | "md5" | "dropbox-content-hash" | ""
}

// Walk streams directory entries to the caller. ShouldDescend is called on each
// directory entry before descending; returning false prunes the entire subtree.
// Entries are never buffered into a full in-memory listing.
Walk(ctx context.Context, root string, shouldDescend func(relDir string) bool) (<-chan Entry, <-chan error)
```

**Comparison algorithm negotiation (C3).** The `CompareEngine` inspects both sides' `CompareCapabilities` and resolves the comparison algorithm for the mapping:

1. If both sides expose the **same** `HashAlgorithm` → compare server-side hashes directly. No transfer required.
2. Otherwise (mismatched or absent algorithms) → read content from both sides and compute SHA-256. For a cloud side this means a download. This is the accepted cost of certainty when the user chose checksum mode.
3. Short-circuit: if sizes already differ, the files differ — no hashing is performed.

The `size_and_date` strategy uses capability negotiation and never triggers a download. Comparison strategy is set **per mapping**. At catalog-save time, each mapping's chosen strategy is validated against that mapping's two endpoints. For a `size_and_date` mapping on a cloud object store — where the modified time might reflect upload time rather than original modification time — the editor surfaces this explicitly: the mapping compares by **size only** (the unreliable date half is dropped, not silently trusted) or the user switches it to `checksum`.

**Traversal and filtering (S6).** Filters are scoped per mapping, so the engine builds predicates **once per mapping**. At the start of each mapping the `FilterEngine` loads the relevant `filter_rule` rows in one query — the catalog-level rules (`mapping_id IS NULL AND catalog_id IS NOT NULL`) plus that mapping's own rows — and builds:

- a **set** of `dir_anywhere` directory names (O(1) lookup per directory),
- a **set** of `anchored_path` relative paths (O(1) lookup per entry),
- a compiled list of doublestar `glob` patterns (matched per file).

It supplies a `ShouldDescend(relDir string) bool` predicate to `Walk`. The predicate is built from the two prunable sets; pruning logic lives in the `FilterEngine` while each adapter executes the skip in the way natural to it (local: `filepath.SkipDir`; cloud: don't list the prefix). `CompareEngine` and `FilterEngine` both honor `catalog.case_sensitivity` (`sensitive` | `insensitive`); set lookups use case-folded keys when `insensitive`.

**Cloud path identity (M4).** Cloud adapters store the provider's stable identifier (e.g., a folder ID or bucket prefix) internally and map it to `relative_path` for all engine interactions. Cloud object store listing can be **eventually consistent** — the engine must not assume read-after-write for listings; re-list rather than cache aggressively.

---

## SecretStore Port and Credential Lifecycle (C4)

Secrets (API keys, OAuth tokens) never sit in `app.db`. The database stores only a non-secret `credential_ref` on the cloud endpoint row; the actual secret is fetched from the OS credential store by that reference.

```mermaid
sequenceDiagram
    participant User
    participant UI
    participant CatalogMgr
    participant SecretStore
    participant OSKeychain["OS Keychain (macOS / Windows / Linux)"]

    User->>UI: Configure cloud destination (OAuth or API key)
    UI->>CatalogMgr: SaveCredential(provider, secret)
    CatalogMgr->>SecretStore: Store(ref, secret)
    SecretStore->>OSKeychain: Write to keychain entry
    OSKeychain-->>SecretStore: OK
    SecretStore-->>CatalogMgr: credential_ref
    CatalogMgr->>StateDB: Save endpoint row with credential_ref (no secret)

    Note over CatalogMgr,SecretStore: Fail-fast validation at catalog-save and pre-sync,\nnot at process startup (per-catalog credentials\ndon't exist until the catalog is configured)

    User->>UI: Run sync
    UI->>SyncEngine: ExecuteSync(ctx, previewId)
    SyncEngine->>SecretStore: Fetch(credential_ref)
    SecretStore->>OSKeychain: Read keychain entry
    OSKeychain-->>SecretStore: secret
    SecretStore-->>SyncEngine: secret (injected into adapter)
```

**OAuth flow.** The authorization-code flow runs inside the app: the user completes the browser consent screen, the app receives the authorization code, exchanges it for access + refresh tokens, and stores the **refresh token** in the OS keychain under `credential_ref`. At sync time the adapter loads the refresh token and obtains a short-lived access token; on expiry the adapter refreshes automatically. Persistent refresh failures surface as an explicit re-authorization prompt in the UI — never a silent degradation.

**`SecretStore` is a port** so the OS keychain is injected at the composition root. Tests supply a fake in-memory implementation without any OS interaction.

---

## Composition Root and Startup (M1, M5)

The composition root (`cmd/synchronizer/main.go`) is responsible for all environment-specific wiring:

1. **Single-instance lock (M5).** Acquire a lockfile or OS primitive at startup. A second launch focuses the existing window and exits immediately — it does not touch `app.db` or open a new window.

2. **App-global config validation.** Required values (database path, operational log path) are validated at startup. Missing required config is fatal — no fallbacks, no silent defaults.

   - `app.db` path resolves to the per-OS application data directory:
     - macOS: `~/Library/Application Support/file-synchronizer/app.db`
     - Windows: `%APPDATA%\file-synchronizer\app.db`
     - Linux: `$XDG_DATA_HOME/file-synchronizer/app.db` (fallback: `~/.local/share/file-synchronizer/app.db`)
   - The resolved path is **injected** into the SQLite adapter — tests pass a temp path; no `os.Getenv` branch exists in business logic.

3. **Forward-only migrations.** Before serving any request, the composition root applies all pending numbered migrations from the `schema_migrations` table. A migration failure is fatal (fail fast); no silent auto-fixups.

4. **Adapter injection.** The composition root constructs concrete adapters (SQLite, local filesystem, OS keychain, cloud SDKs) and injects them into the core engines. No core component selects or branches on implementation type.

---

## Concurrency and Application Interaction Model (S8)

- **Sequential file execution.** Files within a sync run are processed one at a time. This keeps the `ctx.Done()` stop model and per-file error accounting straightforward.
- **One active sync application-wide.** Starting a second sync while one is running is disallowed (the UI disables the button). This avoids SQLite write contention and state races.
- **Catalog edits are blocked** for a catalog while it is syncing. Previews of other catalogs are allowed (read-only queries only).
- **SQLite in WAL mode.** A single writer with WAL mode keeps concurrent reads (log viewing, preview browsing) responsive during an active sync write.

---

## Logging (M2)

Two distinct logging concerns exist in the application; they must not be conflated:

| Concern | Mechanism | Location | Purpose |
| --- | --- | --- | --- |
| **Sync activity log** | `LogPort` (interface) | SQLite `sync_log` / `sync_log_entry` tables | Per-file actions, errors, and run summaries. Queryable from the UI (History screen). |
| **Operational log** | Standalone rotating file logger | App-data dir (e.g. `app.log`) | Startup events, adapter errors, crashes, migration results. Default level: `info`. Not a port the core depends on. |

The `LogPort` is injected into the `SyncEngine` as a dependency. The operational logger is wired at the composition root and used only by infrastructure code (adapters, startup) — never by business logic in the core.

---

## Deployment Model

File Synchronizer is a single binary desktop application. There is no server, no network service, and no external runtime dependency beyond the host OS and any cloud provider credentials the user configures.

```mermaid
graph TD
    Binary["file-synchronizer (binary)"]
    SQLiteFile["app.db (SQLite, WAL mode)\nstate + logs + preview staging"]
    SecretStore["OS Credential Store\n(macOS Keychain / Windows Credential Manager\n/ Linux Secret Service)\ncredential_ref → actual secret"]
    FS["Local Filesystem"]
    ExtDrives["External / Network Drives"]
    CloudProviders["Cloud Storage APIs"]
    AppLog["Operational Log\n(rotating file, app-data dir)"]

    Binary --> SQLiteFile
    Binary --> SecretStore
    Binary --> FS
    Binary --> ExtDrives
    Binary --> CloudProviders
    Binary --> AppLog
```

> `app.db` holds no secrets. The `credential_ref` column on cloud endpoint rows is a lookup key into the OS credential store. Cloud adapters resolve the actual token at runtime via the injected `SecretStore` port.

---

## Future Memory Optimizations

Currently, `SyncEngine.Scan` buffers file entries from both the source and destination into in-memory Go maps (`map[string]port.Entry`) before comparison, and returns a massive `[]port.PreviewItem` slice. For 500k+ files, this can push memory usage over 1GB due to Go's map overhead and garbage collection.

If memory usage at massive scale becomes a priority over simplicity, there are two documented paths forward to achieve an O(1) constant memory scan:

1. **Streaming Two-Pointer Merge (Preferred):**
   - **Concept:** Enforce a strict, uniform sorting contract across all `StoragePort` adapters (e.g., pure lexicographical). Stream entries concurrently from source and destination without buffering, comparing them like a zipper.
   - **Challenge:** `filepath.Walk` (local) sorts directories first, while `ListObjectsV2` (S3) sorts lexicographically. Custom sorting adapters or bounded external merge-sorts would be required to unify the streams.
2. **SQLite Temporary Tables:**
   - **Concept:** Stream all `port.Entry` items directly into a temporary SQLite database attached to the session (`PRAGMA temp_store = MEMORY`), and use a `FULL OUTER JOIN` to determine additions, modifications, and deletions.
   - **Challenge:** Trades memory overhead for disk/parse I/O, slowing down the scan. It also risks coupling the pure logic of `SyncEngine` with SQL semantics, requiring careful interface design to keep the Ports-and-Adapters boundaries clean.
