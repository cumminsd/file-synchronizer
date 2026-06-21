# UI Design

The UI is built with Wails (Go backend, HTML/JS/CSS frontend). It follows a single-window layout with a sidebar for catalog navigation and a main content area.

---

## Screen Flow

```mermaid
flowchart TD
    Start([App Launch]) --> CatalogList[Catalog List]
    CatalogList --> NewCatalog[Create / Edit Catalog]
    CatalogList --> SelectCatalog[Select Catalog]
    CatalogList --> Settings[Settings]
    SelectCatalog --> CatalogDetail[Catalog Detail View]
    CatalogDetail --> RunPreview[Run Preview]
    RunPreview --> PreviewResult[Preview Results]
    PreviewResult --> DeletionCheck{Deletes exceed\nsafety threshold?}
    DeletionCheck -- No --> Confirm{User confirms?}
    DeletionCheck -- Yes --> DeletionWarning[Deletion Safety\nConfirmation Dialog]
    DeletionWarning --> Confirm
    Confirm -- Yes --> SyncProgress[Sync Progress — Running]
    Confirm -- No --> CatalogDetail
    SyncProgress -- User clicks Stop --> Stopping[Sync Progress — Stopping]
    SyncProgress -- Completes normally --> SyncComplete[Sync Summary — Complete]
    SyncProgress -- Completes with file errors --> SyncErrors[Sync Summary — Completed with Errors]
    Stopping -- Current file finishes --> SyncStopped[Sync Summary — Stopped]
    SyncComplete --> CatalogDetail
    SyncErrors --> CatalogDetail
    SyncStopped --> CatalogDetail
    CatalogDetail --> ViewLogs[View Sync Logs]
```

---

## Screens

### 1. Catalog List

The home screen. Shows all catalogs with their last-sync status.

```html
<!--
  Layout sketch (not production code)

  [+ New Catalog]

  ┌─────────────────────────────────────────────────────┐
  │  Name           Last Synced       Status            │
  ├─────────────────────────────────────────────────────┤
  │  Work Docs      2026-03-15 14:30  OK               │
  │  Photos Backup  2026-03-10 09:00  3 Conflicts      │
  │  Project Files  Never             —                 │
  └─────────────────────────────────────────────────────┘
-->
```

---

### 2. Catalog Detail View

Shows the configuration of a selected catalog and provides actions.

```html
<!--
  [Edit]  [Delete]  [Run Preview]

  Name: Work Docs
  Mode: Two-Way
  Case Sensitivity: Sensitive

  Pair 1
    /Users/me/Documents/Work  →  /Volumes/Backup/Work
    Comparison: Checksum
    Excludes:  Folder (anywhere): node_modules  ·  File pattern: **/*.tmp
    Includes:  (all other non-excluded files)

  Pair 2
    /Users/me/Photos          →  /Volumes/Backup/Photos
    Comparison: Size & Date
    Excludes:  File pattern: **/*.raw
    Includes:  **/*.jpg

  [View Sync Logs]
-->
```

---

### 3. Create / Edit Catalog

Form for configuring a catalog.

```html
<!--
  Name:         [____________________]
  Description:  [____________________]

  Sync Mode:    ( ) One-Way (Source → Dest)
                ( ) One-Way (Dest → Source)
                (*) Two-Way

  Case Sensitivity:  (*) Sensitive (default)
                     ( ) Insensitive

  Source / Destination Pairs:
  Each pair has its own source, destination, comparison strategy, and filter
  set. Add a pair per body of content you want synced (e.g. one for photos,
  one for source code).

  ┌─ Pair 1 ───────────────────────────────────────────────────[Remove]─┐
  │  Source:       [Browse...]  /Users/me/Photos                         │
  │  Destination:  [Browse...]  /Volumes/Backup/Photos                   │
  │  Comparison:   (*) Size & Date     ( ) Checksum                     │
  │                                                                      │
  │  Excludes:                                                           │
  │  ┌────────────────────────────────────────────────────────────────┐ │
  │  │  Type                          Pattern / Path        [Remove]  │ │
  │  ├────────────────────────────────────────────────────────────────┤ │
  │  │  Exclude by file pattern  [▾]  **/*.tmp                        │ │
  │  └────────────────────────────────────────────────────────────────┘ │
  │  [+ Add Exclude]                                                     │
  │                                                                      │
  │  Includes:  (optional — leave empty to include all non-excluded)    │
  │  ┌────────────────────────────────────────────────────────────────┐ │
  │  │  Pattern               [Remove]                                │ │
  │  │  **/*.jpg                                                      │ │
  │  └────────────────────────────────────────────────────────────────┘ │
  │  [+ Add Include]                                                     │
  └──────────────────────────────────────────────────────────────────────┘

  ┌─ Pair 2 ───────────────────────────────────────────────────[Remove]─┐
  │  Source:       [Browse...]  /Users/me/Code                           │
  │  Destination:  [Browse...]  s3://my-bucket/code                      │
  │  Comparison:   ( ) Size & Date     (*) Checksum                     │
  │                                                                      │
  │  Excludes:                                                           │
  │  ┌────────────────────────────────────────────────────────────────┐ │
  │  │  Exclude a folder         [▾]  node_modules                    │ │
  │  │  Exclude a specific path  [▾]  /build/scratch.txt              │ │
  │  └────────────────────────────────────────────────────────────────┘ │
  │  [+ Add Exclude]                                                     │
  │  Includes: (all other non-excluded files)                           │
  └──────────────────────────────────────────────────────────────────────┘
  [+ Add Pair]

  For local / external / network sources and destinations, [Browse...] opens a
  native OS folder picker.  For cloud destinations (S3, Google Drive, Dropbox),
  [Browse...] opens the built-in cloud folder picker — credentials / OAuth must
  be configured first, then the user browses the provider and selects a folder.
  The provider's stable identifier (Drive folder ID, S3 bucket+prefix, Dropbox
  path) is stored, not the display name.

  Exclude type options (per row):
    "Exclude a folder"            → kind: dir_anywhere  — skips any directory with
                                    this name at any depth; prunes traversal.
    "Exclude by file pattern"     → kind: glob          — matches files by glob
                                    pattern at any depth (e.g. **/*.tmp).
    "Exclude a specific file or path" → kind: anchored_path — matches the exact
                                    relative path from the sync root (leading /
                                    anchors to root).

  ℹ Filters are per pair. Global excludes also apply to every pair —
    manage them in Settings.

  [Cancel]  [Save]
-->
```

---

### 4. Preview Results

Shows what will happen if the sync runs. No changes have been made yet.

The file list uses **virtual scrolling** — only visible rows are rendered regardless of how many files are in scope. The total count is always displayed.

```html
<!--
  Catalog: Work Docs   Mode: Two-Way
  (Comparison strategy is per pair — shown per row group / in each pair's section)

  Filter: [All ▾]    [Different] [New] [Deleted] [Conflicts]

  Summary: 12,450 to copy, 312 to delete, 2 conflicts, 0 skipped
           Total: 4.2 GB

  ┌───────────────────────────────────────────────────────────┐
  │  Status      File Path                    Size   Action   │
  ├───────────────────────────────────────────────────────────┤
  │  ← Updated   docs/report.docx             1.2MB  →Dest   │
  │  + New       docs/notes.txt               4KB    →Dest   │
  │  ✕ Deleted   docs/old-draft.docx          800KB  Delete  │
  │  ⚠ Conflict  docs/budget.xlsx             200KB  Review  │
  │  ...  (virtual scroll — rows rendered on demand)         │
  └───────────────────────────────────────────────────────────┘

  [Cancel]                                 [Confirm and Sync]
-->
```

#### 4a. Deletion Safety Confirmation Dialog

When the pending run would delete more than the configured percentage of the destination's in-scope files (default 25%), clicking "Confirm and Sync" first shows this dialog instead of proceeding directly. The user must explicitly confirm the deletion count and percentage before the sync begins.

```html
<!--
  ┌──────────────────────────────────────────────────────────────┐
  │                                                              │
  │   Warning: Large Number of Deletions                         │
  │                                                              │
  │   This sync will delete 4,120 of 5,300 destination files     │
  │   (78%).                                                     │
  │                                                              │
  │   This exceeds the deletion safety threshold (25%).          │
  │   Please confirm you intend to delete this many files        │
  │   before the sync proceeds.                                  │
  │                                                              │
  │                       [Cancel]   [Delete and Sync]           │
  └──────────────────────────────────────────────────────────────┘
-->
```

The deletion safety threshold is configurable in Settings. Cancelling returns the user to the Preview Results screen.

---

### 5. Sync Progress

Live view while sync is running. Two sub-states: **Running** and **Stopping**.

```html
<!--
  ── Running state ──────────────────────────────────────────────

  Syncing: Work Docs

  ████████████░░░░░░░░░  60%   (7,470 / 12,450 files)   2.5 GB / 4.2 GB

  Current file: docs/report.docx

  [Stop]

  ── Stopping state (user clicked Stop) ─────────────────────────

  Stopping: Work Docs

  ████████████░░░░░░░░░  60%   (7,470 / 12,450 files)   2.5 GB / 4.2 GB

  Finishing current file: docs/report.docx
  (no further files will be started)

  [Stop button disabled / grayed out]
-->
```

**Stop** completes the file currently in progress, then halts. It never aborts a file mid-copy. The button is disabled once a stop is requested so the user cannot click it again.

---

### 6. Sync Summary

Shown after sync completes or is stopped. The heading reflects the outcome.

The `sync_log.status` field drives which heading is shown: `completed`, `completed_with_errors`, or `stopped`. The Errors count reflects the real `files_errored` value from the database — it is never hardcoded or defaulted to zero. When errors are present, the count is a link that filters the Sync Log Viewer to show only `error` entries.

```html
<!--
  ── Completed ───────────────────────────────

  Sync Complete — Work Docs

  Duration: 3m 42s
  Files copied:   12,450
  Files deleted:     312
  Conflicts:           2  (both skipped)
  Errors:              0

  [View Log]   [Done]

  ── Completed with Errors ───────────────────

  Sync Complete (with errors) — Work Docs

  Duration: 3m 55s
  Files copied:   12,381
  Files deleted:     310
  Conflicts:           2  (both skipped)
  Errors:             69  [View 69 failed files →]

  Some files could not be synced. See the log for error details.

  [View Log]   [Done]

  ── Stopped ─────────────────────────────────

  Sync Stopped — Work Docs

  Stopped after completing 7,471 of 12,450 files.

  Duration: 2m 01s
  Files copied:    7,469
  Files deleted:       2
  Conflicts:           0
  Errors:              0

  [View Log]   [Done]
-->
```

---

### 7. Sync Log Viewer

Timestamped activity log for a past sync run. Uses **virtual scrolling** — only visible rows are rendered, so logs with thousands of entries remain responsive.

```html
<!--
  Sync Log — Work Docs — 2026-03-15 14:30:00
  Status: Stopped (7,471 of 12,450 files)

  ┌──────────────────────────────────────────────────────────────┐
  │  Time         Action           File Path                     │
  ├──────────────────────────────────────────────────────────────┤
  │  14:30:01     copy_to_dest     docs/report.docx              │
  │  14:30:03     delete_dest      docs/old-draft.docx           │
  │  14:30:05     conflict_skip    docs/budget.xlsx              │
  │  ...  (virtual scroll — rows rendered on demand)            │
  └──────────────────────────────────────────────────────────────┘
-->
```

---

### 8. Settings

The Settings screen has two sections: **Global Excludes** and **Sync Log Retention**.

#### Global Excludes

Manages the application-wide exclude list. Accessible from the main nav; applies to every pair of every catalog. A global exclude is **the same kind of rule as a pair filter** — same pattern syntax, same three types, same enable/disable toggle — just stored with no pair (global scope) and always in `exclude` mode. Each rule carries an explicit type (the same three types used in the per-pair Filters editor) so the engine can apply the correct matching and pruning behavior.

```html
<!--
  Settings — Global Excludes
  These rules are excluded from every sync job, regardless of any pair's filters.

  [+ Add Rule]

  ┌───────────────────────────────────────────────────────────────────────────┐
  │  ✓  Type                        Pattern / Name     Description  [Remove]  │
  ├───────────────────────────────────────────────────────────────────────────┤
  │  ✓  Exclude a folder        [▾]  .git              Git internals           │
  │  ✓  Exclude a folder        [▾]  .Trash            macOS trash             │
  │  ✓  Exclude by file pattern [▾]  **/.DS_Store      macOS metadata          │
  │  ✓  Exclude by file pattern [▾]  **/Thumbs.db      Windows thumbnails      │
  │  ✓  Exclude by file pattern [▾]  **/desktop.ini    Windows folder settings │
  │  ✗  Exclude by file pattern [▾]  **/*.log          (disabled)              │
  └───────────────────────────────────────────────────────────────────────────┘

  ✓ = enabled    ✗ = disabled (rule kept but not applied)

  Type options match the per-pair Filters editor:
    "Exclude a folder"             → kind: dir_anywhere
    "Exclude by file pattern"      → kind: glob
    "Exclude a specific file or path" → kind: anchored_path
-->
```

#### Sync Log Retention

Controls how many sync runs are kept per catalog. Older runs beyond the limit are pruned on app start, cascading to their log entries.

```html
<!--
  Settings — Sync Log Retention

  Keep last  [50]  runs per catalog.

  Older runs are removed on app start. Each run's per-file log entries
  are removed along with it.

  [Save]
-->
```
