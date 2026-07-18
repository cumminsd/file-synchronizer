# Feature Specifications

## 1. Catalogs

A **catalog** is a named sync job that groups one or more source/destination mappings. Filters are defined **per mapping** (see §4), so different mappings in the same catalog can target different content with different rules.

### Acceptance Criteria

- User can create, rename, and delete catalogs
- Each catalog has:
  - A name and optional description
  - A sync mode (see §3)
  - One or more source/destination mappings, **each with its own comparison strategy (see §2) and include/exclude filter rules (see §4)**
- Catalog configuration is persisted to SQLite

---

## 2. File Comparison Strategies

Determines how the engine decides whether two files differ.

| Strategy        | Identifier      | Description                                                                                     | Trade-offs                                                                                              |
| --------------- | --------------- | ----------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------- |
| Size & Date     | `size_and_date` | Files differ if **either** their byte size **or** their last-modified timestamp differs. The default. | Fast, metadata-only. Can miss an edit only if it preserves *both* size and mtime (rare). Date half can be unreliable on some cloud object stores (see below). |
| Checksum        | `checksum`      | Certainty-first strategy — uses the best available hash to confirm whether file contents match  | Accurate. May require downloading file content from cloud targets when no common server-side hash exists (cost surfaced in UI). |

"Changed since last sync" in conflict detection uses the same signal as the **mapping's** comparison strategy — if the mapping uses `size_and_date`, conflict detection compares size and mtime; if it uses `checksum`, it uses the stored checksum. The two-way clock policy (UTC mtime with a 2-second tolerance) applies to the date half of `size_and_date` (see §3).

### Checksum Strategy — Hash Resolution

Checksum is the option to reach for when absolute certainty is required. It resolves a comparable hash in this order per mapping:

1. If both sides expose the **same** server-side hash algorithm (e.g. both local → SHA-256; both Google Drive → MD5) — compare those hashes directly. No transfer required.
2. Otherwise — the engine reads both sides and computes SHA-256 to get a comparable result. For a cloud target this means a download. This is the accepted cost of certainty; the user explicitly chose checksum mode for it.

A short-circuit applies: if file sizes already differ, the files differ — no hashing is performed.

### Cloud Target Limitations

Each storage adapter exposes a capability descriptor indicating whether it supports reliable modification times and which hash algorithm (if any) it can provide server-side. The engine uses these capabilities to validate the chosen strategy:

- **Upload-time only modification times**: Some cloud object stores' modified times reflect upload time, not original file modification time, so the *date* half of `size_and_date` is unreliable. For a mapping with such an endpoint using `size_and_date`, the catalog editor surfaces this **explicitly at save time** — the mapping compares by **size only** (the date half is dropped, not silently trusted), or the user switches the mapping to `checksum` for content-accurate comparison.
- **Server-side hashes**: When a provider exposes a server-side hash (e.g., MD5), checksum mode uses it for direct mapping comparisons; otherwise, it falls back to download-to-hash.

When checksum mode on a given mapping will require download-to-hash, the catalog editor and the preview screen show a clear notice that comparison reads file contents from the cloud target and may be slow or incur transfer costs.

### Acceptance Criteria

- Each mapping specifies exactly one comparison strategy: `size_and_date` or `checksum` (a catalog with multiple mappings may mix strategies across them)
- The `size_and_date` strategy flags a file as different when either size or last-modified differs; it uses metadata only and never downloads file content
- The `checksum` strategy uses the best available server-side hash; falls back to download-and-hash when no common algorithm exists
- The catalog editor validates each mapping's chosen strategy against that mapping's endpoints at catalog-save time; for a `size_and_date` mapping on an endpoint with unreliable dates, it surfaces (at save time) that comparison will use size only, or prompts the user to choose `checksum`
- Strategy is configurable per mapping, not catalog-wide
- The UI displays a cost notice whenever checksum mode will require downloading from a cloud target

---

## 3. Sync Modes

| Mode                    | Behavior                                                                                                |
| ----------------------- | ------------------------------------------------------------------------------------------------------- |
| One-Way (Source → Dest) | Source is authoritative. Destination is updated to match source, including deletes.                     |
| One-Way (Dest → Source) | Destination is authoritative. Source is updated to match destination, including deletes.                |
| Two-Way                 | Both locations are updated. Newer file wins. Conflicts flagged when both sides changed since last sync. |

### Deletion Safety

Deletes are **state-driven**: a file is deleted on the destination only if a `file_state` record shows it existed at the last sync and is now absent from the authoritative side.

On a first sync (no prior state), extra files that already exist at the destination have no state record and are therefore **reported as "destination-only"** in the preview and left untouched — they are never deleted on a first run.

The preview clearly distinguishes "will delete (was synced before, now gone from source)" from "exists only on destination (not in scope / never synced)."

**Deletion safety threshold.** When a run would delete more than a configurable percentage of the destination's in-scope files, the preview requires an explicit extra confirmation before the sync can proceed. The default threshold is **25%**. The confirmation dialog states the count and percentage (e.g. "This will delete 4,120 of 5,300 destination files (78%). Confirm?"). The threshold is configurable in Settings.

### Two-Way Clock Policy ("Newer Wins")

Modification times are compared in **UTC** with a **2-second tolerance window** to account for FAT filesystem granularity and minor clock skew between machines.

- If the two sides are within the tolerance window, they are treated as **equal** — no change is applied.
- If both sides have changed since the last sync and their mtimes are within the tolerance window, the file is flagged as a **conflict**.
- If the endpoint's modification time is unreliable (e.g., a cloud object store's upload time), the engine falls back to the negotiated hash (see §2) for that mapping. "Newer wins" is unavailable for such endpoints.

### Acceptance Criteria

- One-way modes propagate deletes only for files that have a prior `file_state` record
- On a first sync, destination-only files are reported in the preview and left untouched
- Two-way mode uses last-sync state (from SQLite) to detect whether both sides have changed (conflict)
- Two-way mtime comparison uses UTC with a 2-second tolerance; within-tolerance = equal; both-changed within tolerance = conflict
- When a run would delete more than the configured threshold (default 25%) of in-scope destination files, an explicit extra confirmation is required before proceeding
- All modes present a preview before any changes are made

---

## 4. Include / Exclude Filters

Filters determine which files are in scope for a given **mapping**. Each mapping in a catalog has its own filter set — for example, one mapping backing up photos and another backing up source code can carry entirely different include/exclude rules. Patterns use standard **glob syntax** (`*`, `?`, `**`) so users can express rules concisely without needing to categorize them by type.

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
| `*.tmp`              | All `.tmp` files in the root of each mapping |
| `**/*.log`           | All `.log` files at any depth                  |
| `**/node_modules/**` | The entire `node_modules` tree at any depth    |
| `**/.git/**`         | The entire `.git` directory at any depth       |
| `Thumbs.db`          | Exact filename in the root only                |
| `**/Thumbs.db`       | Exact filename at any depth                    |

### Exclude Rule Kinds

Each exclude rule has a `kind` that determines how the engine evaluates and prunes it at traversal time:

| `kind`          | Example                              | Anchoring              | Prunable? | Engine behavior                                                           |
| --------------- | ------------------------------------ | ---------------------- | --------- | ------------------------------------------------------------------------- |
| `dir_anywhere`  | `**/node_modules`                    | Floating (any depth)   | Yes       | On each directory entry, if its name is in the dir-name set → skip entire subtree |
| `glob`          | `**/*.tmp`, `**/*.log`               | Floating               | No        | On each file entry, test compiled glob patterns; match → skip the file    |
| `anchored_path` | `/temp/*`, `/project/src/note.txt`   | Anchored to sync root  | Dir: yes / File: no | Exact relative-path lookup in a set; directory → skip subtree, file → skip file |

**Anchoring rules:** a leading `/` anchors the pattern to the sync root (`/temp` matches only `temp` at the top level, not `a/temp`). A `**/` prefix matches at any depth. This mirrors `.gitignore` anchoring behavior.

The `kind` is explicit — not inferred from the pattern — because a pattern like `**/node_modules` is genuinely ambiguous between a directory and a file named `node_modules`.

**Filters scope deletes.** Any file matching a catalog-level or mapping exclude (or failing an active include set) is out of scope for all operations — it is never copied, compared, or deleted. Out-of-scope destination files are invisible to delete logic entirely.

### Case Sensitivity

Each catalog has a `case_sensitivity` setting with values `sensitive` | `insensitive`. This governs both glob/exclude pattern matching and source-to-destination path identity (whether `Foo.txt` and `foo.txt` are treated as the same file).

The default is `sensitive` — it treats paths exactly as written, which is predictable and matches case-sensitive sources (Linux, most cloud object stores). Users syncing to a case-insensitive destination (Windows, macOS default HFS+) should set this to `insensitive` to avoid collisions.

### Acceptance Criteria

- Filters use glob patterns matched against the **relative path** of each file from its sync root
- Each exclude rule has an explicit `kind`: `dir_anywhere`, `glob`, or `anchored_path`
- Filters can be `include` (sync only matching files) or `exclude` (skip matching files)
- Multiple filters per mapping are supported and evaluated in order: excludes first, then includes
- If any include filter is present, only files matching at least one include pattern are considered
- Excluded files and directories are never copied, compared, or deleted — they are out of scope for all operations
- Pattern matching case behavior is controlled by the per-catalog `case_sensitivity` setting (default: `sensitive`)
- Invalid patterns are rejected at catalog-save time with a clear error message

---

## 5. Catalog-level Exclude List

A single application-wide list of glob patterns that are **always excluded**, regardless of which catalog is running. This is the right place for patterns that should never be synced on any job (OS artifacts, temporary files, source control metadata, etc.).

Catalog-level excludes are **the same kind of rule as a mapping filter** — same pattern syntax, same `kind` taxonomy (§4), edited with the same control. The only difference is scope: a catalog-level rule has no mapping (`filter_rule.mapping_id IS NULL`) and applies to every mapping of that catalog, and is always an `exclude`. They live in the same `filter_rule` table; "catalog-level" is a scope, not a separate concept.

### Default Entries (Pre-populated)

| Pattern          | Reason                   |
| ---------------- | ------------------------ |
| `**/.DS_Store`   | macOS folder metadata    |
| `**/Thumbs.db`   | Windows thumbnail cache  |
| `**/.git/**`     | Git repository internals |
| `**/.Trash/**`   | macOS trash              |
| `**/desktop.ini` | Windows folder settings  |

### Acceptance Criteria

- Catalog-level excludes are evaluated **before** any mapping-level filters, on every mapping of that catalog
- Common OS artifacts (e.g., `**/.DS_Store`, `**/.git/**`) are seeded here by default; any file matching a catalog-level exclude pattern is never compared, copied, or deleted — it is out of scope for all operations
- Each catalog-level exclude rule has an explicit `kind`: `dir_anywhere`, `glob`, or `anchored_path` (same taxonomy as mapping filter rules — see §4)
- Catalog-level excludes are stored in SQLite and managed from a dedicated Settings screen
- Users can add, edit, and remove catalog-level exclude patterns
- Users can disable individual catalog-level exclude rules without deleting them (enabled/disabled flag)
- Default entries are seeded on first launch and are editable

---

## 6. Sync Destinations

| Type           | Stored identifier                                        |
| -------------- | -------------------------------------------------------- |
| Local folder   | Absolute filesystem path                                 |
| External drive | Mounted drive path                                       |
| Network drive  | UNC path or mounted network share                        |
| Cloud Object Store | Bucket name + key prefix                                 |
| Cloud Drive A  | Stable folder ID (not display path)                      |
| Cloud Drive B  | Stable folder path                                       |

### Cloud Target Selection

Cloud targets are selected via a **built-in folder picker**: after the user supplies credentials or completes OAuth, they browse the provider in-app and pick a folder. The stored value is the provider's **stable identifier** — e.g., a folder ID, bucket + prefix, or stable path — not a display name that can change. The adapter maps that identifier to and from `relative_path` internally.

### Acceptance Criteria

- Each destination type is implemented as a separate adapter behind the `StoragePort` interface
- Cloud adapters require user-provided credentials (no defaults, no fallbacks)
- Missing or invalid credentials cause an explicit validation error at catalog-save and pre-sync time — no silent degradation
- Cloud targets are selected through the built-in folder picker after authentication; the stable provider identifier is stored
- For a `size_and_date` mapping with a cloud endpoint that doesn't store original modification times, the unreliable date half is surfaced at catalog-save time (comparison falls back to size only, or the user chooses `checksum`) — never silently trusted

---

## 7. Scan & Review (Interactive Reconciliation)

Before any sync executes, the user **scans** and sees a full, **editable** list of what will change. The scan is not a passive confirm screen — the user can override the action on any file before syncing.

### The scan list shows

- Files to be copied (new or updated), with direction
- Files to be deleted (if applicable to the sync mode)
- Files flagged as conflicts (two-way mode only)
- Total file count and total data size for each action category

### Per-file actions

Each row carries a **proposed action** (computed from the mapping's `sync_mode` and comparison) and an editable **chosen action**. The user may override any row to: copy `→ Dest`, copy `← Source`, `Delete`, or `Ignore` (skip this run only). The chosen action is what executes (`preview_item.chosen_action`).

- The `sync_mode` sets the *defaults*; rows whose chosen action deviates from the default are visually flagged.
- **Conflicts are resolved inline with the same action control** — there is no separate conflict-resolution dialog (see §12).
- Multiple rows can be selected and have one action applied in bulk.
- `Ignore` is for the current run only; the file reappears on the next scan. Permanent exclusion uses an exclude filter (§4).

### Acceptance Criteria

- No file operations occur until the user explicitly clicks **Sync**
- User can filter the scan list (see §8) and override any file's action, individually or in bulk
- Any conflict row must be resolved (or set to `Ignore`) before `Sync` proceeds
- User can cancel/leave without any changes being made
- Execution reads each row's `chosen_action`, and re-validates each file just before acting (cheap re-stat: size + mtime) because the scan may be stale by the time the user syncs; if a file changed since the scan was computed, it is re-evaluated or skipped, and the event is recorded in the sync log

---

## 8. Scan Filters

The scan UI supports filtering the list. The **default view is Changes** (everything that will result in an action) — the view the user almost always wants.

| Filter          | Shows                                                                          |
| --------------- | ------------------------------------------------------------------------------ |
| **Changes** *(default)* | Every in-scope file with a pending action — new, modified, deleted, or conflict |
| All (incl. unchanged) | Every **in-scope** file, including the unchanged/in-sync ones (the "would this sync if it changed?" view) |
| New             | Files that exist on one side but not the other (to be copied)                  |
| Modified        | Files that differ between source and destination                               |
| Deleted         | Files that will be deleted                                                     |
| Conflicts       | Files flagged as conflicting (two-way mode)                                    |
| Ignored         | Files the user set to `Ignore` for this run                                    |

**Scope:** the list only ever contains **in-scope files** — those that pass the catalog-level excludes, the mapping's excludes, and (if an include allowlist is present) an include. Files excluded by any filter are never enumerated, stored, or shown — not even under "All (incl. unchanged)". Excluded directories are pruned during the walk and never descended into.

In addition to the category filter, a **path/filename search box** narrows the list by substring — essential when a scan returns tens of thousands of rows. Filters and search compose (e.g. "Deleted" + search `docs/`).

The "All (incl. unchanged)" view requires the scan to retain unchanged in-scope files: `preview_item` persists **every in-scope file** (including `no_change`), not just actionable ones. This is disk-backed and paginated/virtual-scrolled, so memory stays bounded; the cost is scan time and transient preview storage that scale with the **in-scope** file count — not total files on disk, since excluded subtrees are pruned (see §10).

---

## 9. Sync Progress and Logs

### During Sync

- Progress bar with current file name and overall percentage
- Running count of files processed / total
- Bytes transferred / total bytes
- User can request a **graceful stop** at any time (see §11)

### After Sync

- Summary: files copied, deleted, **ignored**, conflicts resolved, **errors**, and whether the sync completed, completed with errors, or was stopped
- Activity log: timestamped list of every action taken, including per-file errors with their error message and context
- Log is persisted to SQLite for later review
- Sync log retention: the last **50 runs per catalog** are kept by default; older runs (and their log entries) are pruned at app start. The retention limit is configurable in Settings.

### Error Model

Per-file failures (permission denied, disk full, network drop, file vanished) are collected rather than fatal. The engine wraps each file operation; on failure it records an `error` log entry with the error message, increments the run's `files_errored` count, and proceeds to the next file. It never silently skips.

A run with `files_errored > 0` ends with status `completed_with_errors`. The sync summary shows the real error count and links to the failed log entries.

### Acceptance Criteria

- Progress bar shows current file name, overall percentage, file count (n / total), and bytes transferred / total bytes
- User can request a graceful stop at any time (see §11)
- Sync summary shows files copied, deleted, skipped, conflicts, and errors
- Per-file failures are recorded as `error` entries in the activity log with full error context
- A run with any per-file failures ends as `completed_with_errors`, distinct from `completed`, `stopped`, and `errored` (fatal setup failure)
- The sync summary error count links to the failed entries in the activity log
- Sync logs are retained for the last 50 runs per catalog by default; the retention limit is configurable in Settings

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

### Scanned-file persistence

The scan persists **every in-scope file** to `preview_item` (including unchanged) so the "All (incl. unchanged)" filter can list them (§8). Excluded files are never enumerated or stored. This is disk-backed and read back by pagination + virtual scrolling, so **memory stays bounded** regardless of tree size. The cost is borne on disk and at scan time: insert volume and transient preview-table size scale with the **in-scope** file count (not total files on disk — excluded subtrees are pruned), and the rows are pruned when the sync completes or is replaced.

### Acceptance Criteria

- Scan results list renders smoothly with 10,000+ entries
- Sync log viewer renders smoothly with 10,000+ entries
- Memory usage does not grow proportionally with file count during scan or sync execution (preview is disk-backed and paginated)
- The scan list reflects status and action via icons (not text/color alone) for fast visual scanning (see UI design)

---

## 11. Graceful Stop

The user can stop a running sync at any time. The engine will **finish copying the current file** before stopping — it never aborts a file transfer mid-copy, which would leave a partial or corrupt file at the destination.

### Behavior

- User clicks **Stop** during sync
- The UI transitions to a **Stopping…** state immediately, indicating the current file will finish
- The engine completes the in-progress file operation, then exits cleanly
- No further file operations are started after the stop is requested
- The sync log records the run as **stopped**, with counts of what completed before the stop

### Atomic Write Invariant

Every file write uses a **write-to-temp then atomic rename** pattern to ensure no partial file is ever left at the destination's final path:

- **Local / external / network targets:** write to a sibling temp file (e.g. `name.ext.fs-tmp`), fsync, then rename over the target.
- **Cloud targets:** use the SDK's multipart or atomic-commit semantics. On failure or stop, incomplete multipart uploads are explicitly aborted — dangling cloud multipart uploads are never left open.

A crash or power loss between write and rename leaves only the temp file, not a partial file at the intended path.

### Implementation

- `SyncEngine.ExecuteSync()` accepts a `context.Context`
- Between each file operation, the engine checks `ctx.Done()` before starting the next file
- The UI calls a Wails-bound `StopSync()` method, which cancels the context
- The engine never cancels a file copy already in progress — cancellation is checked only at the boundary between files
- All storage adapters implement the atomic-write invariant as part of their `StoragePort` contract

### Acceptance Criteria

- Stop button is visible and active throughout the entire sync
- Clicking Stop does not corrupt any file at the destination
- No partial file is ever left at the destination's final path — writes use temp + rename
- Incomplete cloud multipart uploads are aborted on failure or stop
- The sync summary correctly reflects what completed before the stop
- A stopped sync is distinguishable from a completed sync and from an errored sync in the log

---

## 12. Conflict Detection

Uses the persisted last-sync state to identify true conflicts in two-way mode.

### Conflict Condition

A conflict exists when:

1. File exists on both source and destination
2. Both copies have been modified since the last recorded sync state

The comparison signal used to determine "modified" matches the **mapping's** comparison strategy (`size_and_date` or `checksum` — see §2). The two-way clock policy (UTC mtime with 2-second tolerance) applies to the date component of `size_and_date` (see §3).

### Resolution

Conflicts are resolved **inline in the scan list using the same per-file action control as every other row** (§7) — there is no separate conflict dialog. A conflict row's proposed action is `Decide…`; the user picks:

- `→ Dest` (keep source — copy source over destination)
- `← Source` (keep destination — copy destination over source)
- `Ignore` (skip — leave both sides as-is this run)

A conflict that originated as such is recorded in the log with `was_conflict = 1`, so history shows which rows were conflicts and how they were resolved. The `Sync` button is blocked until every conflict row has a chosen action (resolved or `Ignore`).

### Acceptance Criteria

- Last-sync state is stored per file (path + checksum + timestamp) in SQLite
- "Changed since last sync" is evaluated using the same signal as the mapping's comparison strategy
- Conflicts are surfaced in the scan list and resolved via the per-file action control (keep source / keep destination / ignore)
- `Sync` is blocked until all conflicts are resolved or ignored
- Each resolved conflict is logged with `was_conflict = 1` and its chosen action

---

## 13. Filesystem Object Handling

Defines how the engine treats non-regular-file objects encountered during traversal.

### Directories

- Destination directories are created as needed when copying files into them.
- Empty directories are **not synced** by default — only directories that contain at least one in-scope file are created at the destination.
- A destination directory is removed when it becomes empty after in-scope deletes (i.e. all its synced files were deleted and no other in-scope files remain in it).

### Symlinks

Symlinks are **skipped in v1**. The engine logs each skipped symlink as a `skipped` entry. Symlinks are not followed — following them risks cycles and escaping the sync root.

### Permissions and Mode Bits

Permission and mode bits are **out of scope for v1**. The engine copies file content and modification time only. Ownership and permissions at the destination are determined by the process's umask and the target filesystem.

### Unicode Path Normalization

All `relative_path` values are normalized to **NFC** (Unicode canonical composition) for matching and state key storage. This ensures macOS (which uses NFD decomposition) and other platforms reconcile the same filename correctly across sync runs.

### Acceptance Criteria

- Destination directories are created as needed; empty directories are not created by default
- A destination directory is removed when it is left empty after in-scope deletes
- Symlinks encountered during traversal are skipped and logged; they are never followed
- `relative_path` values are normalized to NFC before use in matching, state lookups, and log entries

---

## 14. User Documentation (In-App Help)

The application ships its own user documentation — no internet connection required.

- Documentation is authored as **Markdown in the repository** and **embedded in the binary**
  (Go `//go:embed`), so it is always available and versioned with the app it describes.
- It is reached from a **Help** entry in the Run Workspace top bar, which opens a **Help modal**
  that renders the Markdown (consistent with the workspace + modals model).
- The user can **export/download a copy** (e.g. as HTML) for reading or printing outside the app.

### Acceptance Criteria

- Help is reachable from the main window and works fully offline
- The bundled docs match the shipped version of the app (single source of truth in the repo)
- Help content covers: creating catalogs and mappings, comparison strategies, filters
  (excludes/includes) and catalog-level excludes, the scan/review and per-file actions, conflict
  resolution, sync modes, and the deletion-safety behavior
- The user can export/download a copy of the documentation

---

## Future Features (Out of Scope Now)

- **Scheduling**: Run a catalog sync automatically on a time interval or cron schedule
- **Real-time watching**: Trigger sync when files change (filesystem events)
- **Version history**: Keep previous versions of overwritten files
- **Symlink handling**: Configurable behavior for symlinks (skip / follow / copy as link)
- **Permission preservation**: Preserve permission and mode bits (and ownership where applicable) when syncing to local targets
