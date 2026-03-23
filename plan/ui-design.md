# UI Design

The UI is built with Wails (Go backend, HTML/JS/CSS frontend). It follows a single-window layout with a sidebar for catalog navigation and a main content area.

---

## Screen Flow

```mermaid
flowchart TD
    Start([App Launch]) --> CatalogList[Catalog List]
    CatalogList --> NewCatalog[Create / Edit Catalog]
    CatalogList --> SelectCatalog[Select Catalog]
    CatalogList --> Settings[Settings — Global Excludes]
    SelectCatalog --> CatalogDetail[Catalog Detail View]
    CatalogDetail --> RunPreview[Run Preview]
    RunPreview --> PreviewResult[Preview Results]
    PreviewResult --> Confirm{User confirms?}
    Confirm -- Yes --> SyncProgress[Sync Progress — Running]
    Confirm -- No --> CatalogDetail
    SyncProgress -- User clicks Stop --> Stopping[Sync Progress — Stopping]
    SyncProgress -- Completes normally --> SyncComplete[Sync Summary — Complete]
    Stopping -- Current file finishes --> SyncStopped[Sync Summary — Stopped]
    SyncComplete --> CatalogDetail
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
  Comparison: Checksum

  SOURCE                        DESTINATION
  /Users/me/Documents/Work  →  /Volumes/Backup/Work

  Filters:
    Exclude: **/*.tmp, **/node_modules/**
    Include: (all other files)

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

  Comparison:   (*) Modified Date
                ( ) File Size
                ( ) Checksum

  Source / Destination Pairs:
  ┌──────────────────────────────────────────────────────┐
  │  Source           Destination          [Remove]      │
  │  /path/to/src     /path/to/dest                      │
  └──────────────────────────────────────────────────────┘
  [+ Add Pair]

  Filters:  (glob patterns — * any chars, ** any path segments, ? single char)
  ┌──────────────────────────────────────────────────────┐
  │  Pattern               Mode        [Remove]          │
  │  **/*.tmp              exclude                       │
  │  **/node_modules/**    exclude                       │
  │  **/*.jpg              include                       │
  └──────────────────────────────────────────────────────┘
  [+ Add Filter]
  ℹ Global excludes also apply — manage them in Settings.

  [Cancel]  [Save]
-->
```

---

### 4. Preview Results

Shows what will happen if the sync runs. No changes have been made yet.

The file list uses **virtual scrolling** — only visible rows are rendered regardless of how many files are in scope. The total count is always displayed.

```html
<!--
  Catalog: Work Docs   Mode: Two-Way   Strategy: Checksum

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

### 8. Settings — Global Excludes

Manages the application-wide exclude list. Accessible from the main nav; applies to all catalogs.

```html
<!--
  Settings — Global Excludes
  These patterns are excluded from every sync job, regardless of catalog filters.
  Patterns use glob syntax: * (any chars), ** (any path segments), ? (single char)

  [+ Add Pattern]

  ┌──────────────────────────────────────────────────────────────────┐
  │  ✓  Pattern               Description                 [Remove]  │
  ├──────────────────────────────────────────────────────────────────┤
  │  ✓  **/.DS_Store          macOS folder metadata                  │
  │  ✓  **/Thumbs.db          Windows thumbnail cache                │
  │  ✓  **/.git/**            Git repository internals               │
  │  ✓  **/.Trash/**          macOS trash                            │
  │  ✓  **/desktop.ini        Windows folder settings                │
  │  ✗  **/*.log              (disabled — click to re-enable)        │
  └──────────────────────────────────────────────────────────────────┘

  ✓ = enabled    ✗ = disabled (rule kept but not applied)
-->
```
