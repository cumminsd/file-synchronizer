# Architecture

## Technology Stack

| Layer          | Technology                        | Reason                                                       |
| -------------- | --------------------------------- | ------------------------------------------------------------ |
| Backend        | Go                                | Performance, cross-platform, strong stdlib for file I/O      |
| Frontend       | Wails + HTML/JS/CSS               | Native desktop shell with web-based UI, no Electron overhead |
| Database       | SQLite                            | Embedded, zero-config, suitable for local state and logs     |
| Cloud Adapters | Cloud SDKs (AWS, GDrive, Dropbox) | Official SDKs for each provider                              |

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
```

---

## Sync Flow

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

    User->>UI: Select catalog and trigger sync preview
    UI->>SyncEngine: RunPreview(catalog)
    SyncEngine->>FilterEngine: ApplyFilters(catalog.rules)
    SyncEngine->>Adapter: ListFiles(source)
    SyncEngine->>Adapter: ListFiles(destination)
    SyncEngine->>CompareEngine: Compare(sourceFiles, destFiles)
    CompareEngine-->>SyncEngine: DiffResult
    SyncEngine->>ConflictDetector: DetectConflicts(DiffResult, StateDB)
    ConflictDetector-->>SyncEngine: ConflictReport
    SyncEngine-->>UI: PreviewResult (diffs + conflicts, total bytes)
    User->>UI: Confirm sync
    UI->>SyncEngine: ExecuteSync(ctx, catalog, PreviewResult)
    loop For each file operation
        SyncEngine->>SyncEngine: Check ctx.Done() before starting file
        alt Stop requested
            SyncEngine-->>UI: Stopped (partial SyncResult)
        else Continue
            SyncEngine->>Adapter: CopyFile / DeleteFile
            SyncEngine->>StateDB: UpdateFileState()
            SyncEngine->>LogStore: WriteLog(activity)
            SyncEngine-->>UI: Progress update
        end
    end
    SyncEngine-->>UI: Completion (SyncResult: completed or stopped)
    User->>UI: Click Stop (any time during sync)
    UI->>SyncEngine: StopSync() — cancels ctx
    Note over SyncEngine: Finishes current file, then exits loop
```

> `ExecuteSync` accepts a `context.Context`. Between each file operation, the engine checks `ctx.Done()`. If cancelled, it records a `stopped` result and returns — never mid-copy. The UI calls `StopSync()` (a Wails-bound method) to cancel the context.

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
    end

    subgraph Adapters
        LocalAdapter
        CloudAdapter
        SQLiteStateAdapter
        SQLiteLogAdapter
    end

    SyncEngine --> StoragePort
    SyncEngine --> StatePort
    SyncEngine --> LogPort
    StoragePort --> LocalAdapter
    StoragePort --> CloudAdapter
    StatePort --> SQLiteStateAdapter
    LogPort --> SQLiteLogAdapter
```

> The core sync engine depends only on interfaces (ports). Adapters are injected at startup. This makes the engine independently testable without a real filesystem or database.

---

## Deployment Model

File Synchronizer is a single binary desktop application. There is no server, no network service, and no external runtime dependency beyond the host OS and any cloud provider credentials the user configures.

```mermaid
graph TD
    Binary["file-synchronizer (binary)"]
    SQLiteFile["app.db (SQLite file, local)"]
    CloudCreds["Cloud credentials (env / keychain)"]
    FS["Local Filesystem"]
    ExtDrives["External / Network Drives"]
    CloudProviders["Cloud Storage APIs"]

    Binary --> SQLiteFile
    Binary --> CloudCreds
    Binary --> FS
    Binary --> ExtDrives
    Binary --> CloudProviders
```
