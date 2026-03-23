# Feature Specifications

## 1. Catalogs

A **catalog** is a named sync job that groups one or more source/destination pairs with associated rules and filters.

### Acceptance Criteria

- User can create, rename, and delete catalogs
- Each catalog has:
  - A name and optional description
  - One or more source/destination pairs
  - A sync mode (see §3)
  - Include/exclude filter rules (see §4)
  - A comparison strategy (see §2)
- Catalog configuration is persisted to SQLite

---

## 2. File Comparison Strategies

Determines how the engine decides whether two files differ.

| Strategy      | Description                                                                |
| ------------- | -------------------------------------------------------------------------- |
| Size          | Files differ if their byte sizes do not match                              |
| Modified Date | Files differ if their last-modified timestamps differ                      |
| Checksum      | Files differ if their SHA-256 hashes do not match (slowest, most accurate) |

### Acceptance Criteria

- Each catalog specifies exactly one comparison strategy
- Checksum comparison reads file content; the others use filesystem metadata only
- Strategy is configurable per catalog, not global

---

## 3. Sync Modes

| Mode                    | Behavior                                                                                                |
| ----------------------- | ------------------------------------------------------------------------------------------------------- |
| One-Way (Source → Dest) | Source is authoritative. Destination is updated to match source, including deletes.                     |
| One-Way (Dest → Source) | Destination is authoritative. Source is updated to match destination, including deletes.                |
| Two-Way                 | Both locations are updated. Newer file wins. Conflicts flagged when both sides changed since last sync. |

### Acceptance Criteria

- One-way modes propagate deletes (files removed from source are removed from destination)
- Two-way mode uses last-sync state (from SQLite) to detect whether both sides have changed (conflict)
- All modes present a preview before any changes are made

---

## 4. Include / Exclude Filters

Filters determine which files are in scope for a given catalog. Patterns use standard **glob syntax** (`*`, `?`, `**`) so users can express rules concisely without needing to categorize them by type.

### Glob Pattern Syntax

| Syntax     | Meaning                                       | Example                                     |
| ---------- | --------------------------------------------- | ------------------------------------------- |
| `*`        | Any characters within a single path segment   | `*.tmp` matches `foo.tmp` but not `a/b.tmp` |
| `?`        | Any single character within a path segment    | `file?.txt` matches `file1.txt`             |
| `**`       | Any number of path segments (recursive match) | `**/node_modules/**` matches at any depth   |
| Exact name | Literal filename or folder name               | `Thumbs.db`, `.DS_Store`                    |

### Common Pattern Examples

| Pattern              | Effect                                         |
| -------------------- | ---------------------------------------------- |
| `*.tmp`              | All `.tmp` files in the root of each sync pair |
| `**/*.log`           | All `.log` files at any depth                  |
| `**/node_modules/**` | The entire `node_modules` tree at any depth    |
| `**/.git/**`         | The entire `.git` directory at any depth       |
| `Thumbs.db`          | Exact filename in the root only                |
| `**/Thumbs.db`       | Exact filename at any depth                    |

### Acceptance Criteria

- Filters use glob patterns matched against the **relative path** of each file from its sync root
- Filters can be `include` (sync only matching files) or `exclude` (skip matching files)
- Multiple filters per catalog are supported and evaluated in order: excludes first, then includes
- If any include filter is present, only files matching at least one include pattern are considered
- Pattern matching is **case-insensitive** on Windows and **case-sensitive** on macOS/Linux, matching the host OS default
- Invalid patterns are rejected at catalog-save time with a clear error message

---

## 5. Global Exclude List

A single application-wide list of glob patterns that are **always excluded**, regardless of which catalog is running. This is the right place for patterns that should never be synced on any job (OS artifacts, temporary files, source control metadata, etc.).

### Default Entries (Pre-populated)

| Pattern          | Reason                   |
| ---------------- | ------------------------ |
| `**/.DS_Store`   | macOS folder metadata    |
| `**/Thumbs.db`   | Windows thumbnail cache  |
| `**/.git/**`     | Git repository internals |
| `**/.Trash/**`   | macOS trash              |
| `**/desktop.ini` | Windows folder settings  |

### Acceptance Criteria

- Global excludes are evaluated **before** any catalog-level filters
- A file matching a global exclude pattern is never compared, copied, or deleted — it is silently skipped
- Global excludes are stored in SQLite and managed from a dedicated Settings screen
- Users can add, edit, and remove global exclude patterns
- Users can disable individual global exclude rules without deleting them (enabled/disabled flag)
- Default entries are seeded on first launch and are editable

---

## 6. Sync Destinations

| Type           | Notes                             |
| -------------- | --------------------------------- |
| Local folder   | Standard filesystem path          |
| External drive | Mounted drive path                |
| Network drive  | UNC path or mounted network share |
| AWS S3         | Bucket + prefix                   |
| Google Drive   | Folder ID or path                 |
| Dropbox        | Folder path                       |

### Acceptance Criteria

- Each destination type is implemented as a separate adapter behind the `StoragePort` interface
- Cloud adapters require user-provided credentials (no defaults, no fallbacks)
- Missing or invalid credentials cause an explicit startup/validation error — no silent degradation

---

## 7. Pre-Sync Review UI

Before any sync executes, the user sees a full preview of what will change.

### Preview Shows

- Files to be copied (new or updated), with direction
- Files to be deleted (if applicable to the sync mode)
- Files flagged as conflicts (two-way mode only)
- Total file count and total data size for each action category

### Acceptance Criteria

- No file operations occur until the user explicitly confirms
- User can filter the preview list (see §8)
- User can cancel without any changes being made

---

## 8. Preview Filters

The preview UI supports filtering the list of pending changes.

| Filter         | Shows                                            |
| -------------- | ------------------------------------------------ |
| All            | Every file in scope                              |
| Different only | Files that differ between source and destination |
| New only       | Files that exist on one side but not the other   |
| Deleted only   | Files that will be deleted                       |
| Conflicts only | Files flagged as conflicting (two-way mode)      |

---

## 9. Sync Progress and Logs

### During Sync

- Progress bar with current file name and overall percentage
- Running count of files processed / total
- Bytes transferred / total bytes
- User can request a **graceful stop** at any time (see §11)

### After Sync

- Summary: files copied, deleted, skipped, conflicts, and whether the sync completed or was stopped
- Activity log: timestamped list of every action taken
- Log is persisted to SQLite for later review

---

## 10. Large-Scale Performance

Syncs may involve thousands of files and many gigabytes of data. The application must handle this without degrading.

### File List Rendering

- The preview results list and the sync log viewer must use **virtual scrolling**: only the visible rows are rendered in the DOM at any time
- The total number of pending changes or log entries is displayed even if the list is long (e.g. "12,450 files")
- No hard cap on the number of files in scope — the engine processes them iteratively, not by loading all metadata into memory at once

### Progress Display

- Both file count (`n / total`) and bytes transferred (`X MB / Y GB`) are shown during sync
- Byte totals are computed during the preview phase so the progress bar is accurate from the start

### Acceptance Criteria

- Preview results list renders smoothly with 10,000+ entries
- Sync log viewer renders smoothly with 10,000+ entries
- Memory usage does not grow proportionally with file count during sync execution

---

## 11. Graceful Stop

The user can stop a running sync at any time. The engine will **finish copying the current file** before stopping — it never aborts a file transfer mid-copy, which would leave a partial or corrupt file at the destination.

### Behavior

- User clicks **Stop** during sync
- The UI transitions to a **Stopping…** state immediately, indicating the current file will finish
- The engine completes the in-progress file operation, then exits cleanly
- No further file operations are started after the stop is requested
- The sync log records the run as **stopped**, with counts of what completed before the stop

### Implementation

- `SyncEngine.ExecuteSync()` accepts a `context.Context`
- Between each file operation, the engine checks `ctx.Done()` before starting the next file
- The UI calls a Wails-bound `StopSync()` method, which cancels the context
- The engine never cancels a file copy already in progress — cancellation is checked only at the boundary between files

### Acceptance Criteria

- Stop button is visible and active throughout the entire sync
- Clicking Stop does not corrupt any file at the destination
- The sync summary correctly reflects what completed before the stop
- A stopped sync is distinguishable from a completed sync and from an errored sync in the log

---

## 10. Conflict Detection

Uses the persisted last-sync state to identify true conflicts in two-way mode.

### Conflict Condition

A conflict exists when:

1. File exists on both source and destination
2. Both copies have been modified since the last recorded sync state

### Acceptance Criteria

- Last-sync state is stored per file (path + checksum + timestamp) in SQLite
- Conflicts are surfaced in the preview — user must choose how to resolve
- Conflict resolution options: keep source, keep destination, or skip

---

## Future Features (Out of Scope Now)

- **Scheduling**: Run a catalog sync automatically on a time interval or cron schedule
- **Real-time watching**: Trigger sync when files change (filesystem events)
- **Version history**: Keep previous versions of overwritten files
