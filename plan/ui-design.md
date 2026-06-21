# UI Design

The UI is built with Wails (Go backend, HTML/JS/CSS frontend). It uses a **single main window** — the Run Workspace — and all secondary interactions (configuration, progress, summary, history, logs) are modals. The frontend library is deliberately left unspecified; choose whatever stays lightweight and maintainable. Dark/light mode is toggled from the top bar, persisted to settings, and defaults to the OS preference.

---

## Screen Flow

```mermaid
flowchart TD
    Start([App Launch]) --> HasCatalogs{Any catalogs\nexist?}
    HasCatalogs -- Yes --> RunWorkspace[Run Workspace\nlast-used catalog]
    HasCatalogs -- No --> NewCatalogModal[New Catalog modal\nauto-opened]
    NewCatalogModal --> RunWorkspace

    RunWorkspace --> ScanClick[User clicks Scan]
    ScanClick --> ChangeList[Editable Change List\nshown in workspace]
    ChangeList --> AdjustActions[User adjusts\nper-file actions]
    AdjustActions --> SyncClick[User clicks Sync]
    SyncClick --> DeletionCheck{Deletions exceed\nsafety threshold?}
    DeletionCheck -- No --> ProgressModal[Progress modal]
    DeletionCheck -- Yes --> DeletionConfirm[Deletion-safety\nconfirm modal]
    DeletionConfirm -- Cancel --> ChangeList
    DeletionConfirm -- Delete and Sync --> ProgressModal

    ProgressModal -- User clicks Stop --> Stopping[Progress modal\nStopping state]
    ProgressModal -- Completes normally --> SummaryModal[Summary modal\nComplete]
    ProgressModal -- Completes with errors --> SummaryModal
    Stopping -- Current file finishes --> SummaryModal
    SummaryModal -- Done --> RunWorkspace

    RunWorkspace --> EditCatalogModal[Edit Catalog modal]
    RunWorkspace --> EditMappingModal[Edit Mapping / New Mapping modal]
    RunWorkspace --> SettingsModal[Settings modal]
    RunWorkspace --> HistoryModal[History modal]
    HistoryModal --> LogViewerModal[Log Viewer modal]
    SummaryModal --> LogViewerModal
```

---

## 1. Run Workspace

The persistent home view. Always visible behind any open modal.

**Top bar** — catalog selector dropdown (switch between catalogs), [Edit Catalog], [Settings], [History], [+ New Catalog], and a dark/light mode toggle. One active sync at a time: while a sync is running, [Scan] and the catalog selector are disabled.

**Left column** — lists the current catalog's `mapping` rows. Each mapping row shows a checkbox (include/exclude this mapping for the current run; selection is remembered per catalog and defaults to all selected), a summary line showing `source_path -> destination_path` and the mapping's `comparison_strategy` (`Size & Date` or `Checksum`), and a pencil button that opens the Edit Mapping modal. A [+ Add Mapping] action at the bottom opens the New Mapping modal.

**Main area** — starts in a Ready state with a [Scan] button. After a successful scan, it shows the editable change list (see Section 2).

```html
<!--
  Layout sketch (not production code)

  ┌──────────────────────────────────────────────────────────────────────────┐
  │  [Work Docs ▾]  [Edit Catalog]  [Settings]  [History]  [+ New Catalog]  ☀│
  ├────────────────────────┬─────────────────────────────────────────────────┤
  │  MAPPINGS                 │                                                  │
  │                        │                                                  │
  │  [✓] /Users/me/Docs    │      Ready to sync — 2 mappings selected           │
  │       → /Vol/Backup    │                                                  │
  │       Size & Date  ✏   │               [  Scan  ]                        │
  │                        │                                                  │
  │  [✓] /Users/me/Photos  │                                                  │
  │       → /Vol/Photos    │                                                  │
  │       Checksum  ✏      │                                                  │
  │                        │                                                  │
  │  [+ Add Mapping]          │                                                  │
  └────────────────────────┴─────────────────────────────────────────────────┘
-->
```

---

## 2. Scan Results (Editable Change List)

The editable reconciliation view — the heart of the app. Replaces the main area after a scan completes. The user reviews the proposed changes, overrides individual file actions as needed, then clicks [Sync].

**Filters** — a category filter (default **Changes**) plus a **path/filename search box**; the two compose. Categories: **Changes** (default — all pending actions), **All (incl. unchanged)** (every in-scope file, including unchanged/in-sync), **New**, **Modified**, **Deleted**, **Conflicts**, **Ignored**. The list only ever contains **in-scope** files — anything removed by a global/mapping exclude or a non-matching include is never shown, even here. The header shows the count for the active filter and total bytes.

**Virtual scrolling** — only visible rows are rendered regardless of total file count. The total count is always displayed. Large lists (10 000+ files) stay responsive. (The "All (incl. unchanged)" view is backed by `preview_item` rows for every in-scope file; it is paginated, so memory stays bounded — see data-model / features §10.)

**Per-mapping grouping** — rows are grouped under their `mapping` with a collapsible heading.

**Icons** — every row carries a **status icon** (what the file is) and the ACTION control shows a **direction/action icon** (what will happen), so the list is scannable at a glance without reading text. Icon meaning is reinforced by color but never conveyed by color alone (colorblind- and theme-safe):

| Status icon | Meaning | Action icon | Meaning |
| --- | --- | --- | --- |
| `+` New | exists on one side only | `→` | copy to destination |
| `±` Modified | differs | `←` | copy to source |
| `🗑` Deleted | will be removed | `🗑` | delete |
| `⚠` Conflict | both sides changed | `⊘` | ignore (this run) |
| `=` Unchanged | identical (shown only under "All (incl. unchanged)") | `?` | decide (unresolved conflict) |

A deviation marker (⚑) flags any row whose chosen action differs from the `sync_mode` default. Icons come from **Lucide** (`lucide-svelte`) — see Technology Stack.

**Each row** shows: a status icon, file path, size, and an editable ACTION control (with its direction/action icon). Action options: `→ Dest` (copy to destination), `← Source` (copy to source), `Delete`, `Ignore` (skip this run only). The catalog's `sync_mode` generates the DEFAULT proposed action for each row; any row may be overridden.

**Conflicts** — when a two-way scan finds that both sides changed since last sync, those rows appear under the Conflicts tab. Their default action is `Decide...` (a prompt state). The user resolves them using the same ACTION control as every other row: pick `-> Dest`, `<- Source`, or `Ignore`. There is no separate conflict-resolution modal; the ACTION control is the resolution mechanism for all rows including conflicts.

**Multi-select** — the user can select multiple rows (or select all rows in the current filter tab) and apply one action to all selected rows at once. A checkbox on each row, a select-all checkbox in the header, and a bulk-apply bar appear when one or more rows are selected.

**Ignore semantics** — setting a row's action to `Ignore` skips that file for the current run only. The file reappears on the next scan. Permanent exclusion is done by adding an exclude filter to the mapping (via Edit Mapping).

**[Sync] button** — executes the chosen actions. If the run would delete more than the configured threshold (default 25%) of a destination's in-scope files, the Deletion-safety confirm modal appears first.

```html
<!--
  Layout sketch (not production code)

  Catalog: Work Docs   Mode: Two-Way

  [ *Changes* ] [ All (incl. unchanged) ] [ New ] [ Modified ] [ Deleted ] [ Conflicts ] [ Ignored ]
  🔍 [ search path/filename________ ]            Showing 12,762 changes · 4.2 GB

  ┌───────────────────────────────────────────────────────────────────────────────┐
  │  [✓]  Status        File Path                      Size    Action             │
  ├───────────────────────────────────────────────────────────────────────────────┤
  │  ▼ Mapping 1: /Users/me/Docs → /Vol/Backup/Docs  (Size & Date)                  │
  ├───────────────────────────────────────────────────────────────────────────────┤
  │  [ ]  ↔ Different   docs/report.docx                1.2MB  [-> Dest     ▾]   │
  │  [ ]  + New         docs/notes.txt                  4KB    [-> Dest     ▾]   │
  │  [ ]  - Deleted     docs/old-draft.docx             800KB  [Delete      ▾] ⚑ │
  │  [ ]  ⚠ Conflict    docs/budget.xlsx                200KB  [Decide...   ▾]   │
  │  ...  (virtual scroll — rows rendered on demand)                              │
  ├───────────────────────────────────────────────────────────────────────────────┤
  │  ▼ Mapping 2: /Users/me/Photos → /Vol/Photos  (Checksum)                        │
  ├───────────────────────────────────────────────────────────────────────────────┤
  │  [ ]  + New         2026/IMG_4201.jpg               3.8MB  [-> Dest     ▾]   │
  │  ...                                                                          │
  └───────────────────────────────────────────────────────────────────────────────┘

  ⚑ = action deviates from sync_mode default

  ── When rows are selected ──────────────────────────────────────────────────────
  │  3 rows selected   Apply to all:  [-> Dest ▾]   [Apply]   [Deselect]         │
  ────────────────────────────────────────────────────────────────────────────────

                                                    [Cancel Scan]    [Sync]
-->
```

---

## 3. Modals

### 3a. Edit Catalog

Edits catalog-level settings. Sync Mode sets the default proposed action for each scan row; per-file overrides in the change list may deviate from it.

```html
<!--
  ┌─ Edit Catalog ────────────────────────────────────────────────────────┐
  │                                                                        │
  │  Name:         [Work Docs__________________]                           │
  │  Description:  [____________________________________]                  │
  │                                                                        │
  │  Sync Mode:    (*) One-Way (Source → Dest)                             │
  │                ( ) One-Way (Dest → Source)                             │
  │                ( ) Two-Way                                             │
  │                                                                        │
  │  Case Sensitivity:  (*) Sensitive (default)                            │
  │                     ( ) Insensitive                                    │
  │                                                                        │
  │                                     [Cancel]   [Save]                  │
  └────────────────────────────────────────────────────────────────────────┘
-->
```

`sync_mode` values stored: `one_way_source` | `one_way_dest` | `two_way`. `case_sensitivity` values stored: `sensitive` | `insensitive`.

---

### 3b. Edit Mapping / New Mapping

Same modal; New opens empty. Sectioned to stay scannable at any mapping complexity. Scroll within the modal when the filters list is long.

**ENDPOINTS** — Source and Destination each have a type dropdown (`local` | `external` | `network` | `s3` | `gdrive` | `dropbox`), a path/identifier field, and a [Browse...] button. For `local`, `external`, and `network` types [Browse...] opens the native OS folder picker. For `s3`, `gdrive`, and `dropbox` types [Browse...] opens the built-in cloud folder picker (credentials or OAuth must be configured first); the provider's stable identifier (Google Drive folder ID, S3 bucket+prefix, Dropbox path) is stored in `mapping.source_path` / `destination_path`, not the display name.

**COMPARISON** — radio buttons for the mapping's `comparison_strategy`. When the user selects `Size & Date` for a mapping with an S3 endpoint, a notice is shown inline: "S3's LastModified is upload time and is unreliable for date comparison. This mapping will compare by size only. Switch to Checksum for certainty."

**FILTERS (this mapping).** Two sub-lists: **Excludes** and **Includes**. Each row has a Type selector, the pattern or path, an optional description field, and an enabled checkbox. The filter area scrolls within the modal if the lists grow long. Global excludes (managed in Settings) also apply to every mapping and are not listed here.

- **Excludes** remove files from scope.
- **Includes** are an optional **allowlist**: leave the Includes list **empty to sync everything** (the implicit default — there is no literal `**/*` row). Add includes only to restrict the mapping to matching files (e.g. `**/*.jpg` for a photos mapping). When any include is present, only files matching an include are in scope. **Excludes always win over includes.**

```html
<!--
  ┌─ Edit Mapping ─────────────────────────────────────────────────────────────────┐
  │                                                                              │
  │  ENDPOINTS                                                                   │
  │  ─────────────────────────────────────────────────────────────────────────  │
  │  Source                                                                      │
  │    Type:  [local          ▾]   Path:  [/Users/me/Photos___________] [Browse] │
  │                                                                              │
  │  Destination                                                                 │
  │    Type:  [s3             ▾]   Path:  [s3://bucket/photos__________] [Browse]│
  │                                                                              │
  │  COMPARISON                                                                  │
  │  ─────────────────────────────────────────────────────────────────────────  │
  │    (*) Size & Date    ( ) Checksum                                           │
  │                                                                              │
  │  EXCLUDES (this mapping)                                                       │
  │  ─────────────────────────────────────────────────────────────────────────  │
  │  ┌──────────────────────────────────────────────────────────────────────┐   │
  │  │  [✓]  Type                              Pattern / Path   Description │   │
  │  ├──────────────────────────────────────────────────────────────────────┤   │
  │  │  [✓]  [Exclude a folder           ▾]   node_modules     [         ] │   │
  │  │  [✓]  [Exclude by file pattern    ▾]   **/*.tmp         [         ] │   │
  │  └──────────────────────────────────────────────────────────────────────┘   │
  │  [+ Add exclude]                                                             │
  │                                                                              │
  │  INCLUDES (this mapping) — optional allowlist; empty = sync everything         │
  │  ─────────────────────────────────────────────────────────────────────────  │
  │  ┌──────────────────────────────────────────────────────────────────────┐   │
  │  │  [✓]  Type                              Pattern / Path   Description │   │
  │  ├──────────────────────────────────────────────────────────────────────┤   │
  │  │  [✓]  [Include by file pattern    ▾]   **/*.jpg         [photos]   │   │
  │  └──────────────────────────────────────────────────────────────────────┘   │
  │  [+ Add include]                                                            │
  │                                                                              │
  │  ℹ Global excludes (DS_Store, Thumbs.db, .git, etc.) also apply here.       │
  │    Manage them in Settings.                                                  │
  │                                                                              │
  │                                               [Cancel]   [Save]             │
  └──────────────────────────────────────────────────────────────────────────────┘
-->
```

Both excludes and includes use the same three kinds (`filter_rule.kind`):

- "...a folder" — `kind: dir_anywhere` — matches any directory with this name at any depth; excludes of this kind prune traversal.
- "...by file pattern" — `kind: glob` — matches files by glob pattern at any depth (e.g. `**/*.tmp`, `**/*.jpg`).
- "...a specific file or path" — `kind: anchored_path` — matches the exact relative path from the sync root (leading `/` anchors to root).

Global excludes (Settings) are exclude-only — there is no global include, since an application-wide allowlist would be nonsensical.

---

### 3c. Settings

Two sections: Global Excludes and Sync Log Retention. An Appearance section controls the theme.

**Global Excludes** — application-wide `filter_rule` rows where `mapping_id IS NULL`. They use the same three-kind taxonomy and enable toggle as mapping-level excludes. The seeded OS-artifact defaults are shown pre-populated and are editable.

**Sync Log Retention** — configures how many sync runs to keep per catalog. Pruning runs at app start, cascading to `sync_log_entry` rows.

**Appearance** — theme selector.

```html
<!--
  ┌─ Settings ──────────────────────────────────────────────────────────────────┐
  │                                                                              │
  │  GLOBAL EXCLUDES                                                             │
  │  These rules apply to every mapping of every catalog.                          │
  │  ─────────────────────────────────────────────────────────────────────────  │
  │  [+ Add Pattern]                                                             │
  │  ┌──────────────────────────────────────────────────────────────────────┐   │
  │  │  [✓]  Type                              Pattern / Name   Description │   │
  │  ├──────────────────────────────────────────────────────────────────────┤   │
  │  │  [✓]  [Exclude by file pattern    ▾]   **/.DS_Store     macOS meta  │   │
  │  │  [✓]  [Exclude by file pattern    ▾]   **/Thumbs.db     Win thumbs  │   │
  │  │  [✓]  [Exclude a folder           ▾]   .git             Git intern  │   │
  │  │  [✓]  [Exclude a folder           ▾]   .Trash           macOS trash │   │
  │  │  [✓]  [Exclude by file pattern    ▾]   **/desktop.ini   Win folder  │   │
  │  │  [ ]  [Exclude by file pattern    ▾]   **/*.log         (disabled)  │   │
  │  └──────────────────────────────────────────────────────────────────────┘   │
  │  [✓] = enabled    [ ] = disabled (rule kept but not applied)                │
  │                                                                              │
  │  SYNC LOG RETENTION                                                          │
  │  ─────────────────────────────────────────────────────────────────────────  │
  │  Keep last  [50]  runs per catalog.                                          │
  │  Older runs are removed on app start. Per-file log entries are removed       │
  │  along with their run.                                                       │
  │                                                                              │
  │  APPEARANCE                                                                  │
  │  ─────────────────────────────────────────────────────────────────────────  │
  │  Theme:  ( ) Dark   ( ) Light   (*) System (default)                        │
  │                                                                              │
  │                                                          [Save]             │
  └──────────────────────────────────────────────────────────────────────────────┘
-->
```

---

### 3d. Deletion-Safety Confirm

Shown before a sync executes when the run would delete more than the configured percentage (default 25%) of a destination's in-scope files. States the exact count and percentage. Cancelling returns to the scan results (the change list remains intact).

```html
<!--
  ┌────────────────────────────────────────────────────────────────────────┐
  │                                                                        │
  │   Warning: Large Number of Deletions                                   │
  │                                                                        │
  │   This will delete 4,120 of 5,300 destination files (78%).            │
  │                                                                        │
  │   This exceeds the deletion safety threshold (25%).                    │
  │   Please confirm you intend to delete this many files before           │
  │   the sync proceeds.                                                   │
  │                                                                        │
  │                              [Cancel]   [Delete and Sync]              │
  └────────────────────────────────────────────────────────────────────────┘
-->
```

---

### 3e. Progress

Live modal during a sync run. Blocks interaction with the workspace behind it — only one sync runs at a time. Two sub-states: Running and Stopping.

Per-file errors are collected and counted without halting the run (continue-and-collect). The Errors counter increments in real time.

Clicking [Stop] transitions to the Stopping state: the current file is completed, no further files are started, and the [Stop] button becomes disabled to prevent a second click.

```html
<!--
  ── Running ────────────────────────────────────────────────────────────────────

  ┌─ Syncing: Work Docs ─────────────────────────────────────────────────────┐
  │                                                                           │
  │  ████████████░░░░░░░░░  60%                                               │
  │                                                                           │
  │  Copying:   7,470 / 12,450 files  (2,980 left)                           │
  │  Deleting:      0 /    312 files  (  312 left)                            │
  │  Bytes:     2.5 GB /   4.2 GB                                             │
  │  Errors:    0                                                             │
  │                                                                           │
  │  Current file: docs/report.docx                                           │
  │                                                                           │
  │                                                          [Stop]           │
  └───────────────────────────────────────────────────────────────────────────┘

  ── Stopping (user clicked Stop) ───────────────────────────────────────────────

  ┌─ Stopping: Work Docs ────────────────────────────────────────────────────┐
  │                                                                           │
  │  ████████████░░░░░░░░░  60%                                               │
  │                                                                           │
  │  Copying:   7,470 / 12,450 files  (2,980 left)                           │
  │  Deleting:      0 /    312 files  (  312 left)                            │
  │  Bytes:     2.5 GB /   4.2 GB                                             │
  │  Errors:    0                                                             │
  │                                                                           │
  │  Finishing current file: docs/report.docx                                 │
  │  (no further files will be started)                                       │
  │                                                                           │
  │                                                    [Stop — disabled]      │
  └───────────────────────────────────────────────────────────────────────────┘
-->
```

---

### 3f. Summary

Shown on completion, completion with errors, or after a graceful stop. The heading reflects `sync_log.status`. The Errors count displays the real `files_errored` value — never hardcoded. When errors are present, the count is a link that opens the Log Viewer filtered to `error` entries.

[View Log] opens the Log Viewer modal. [Done] closes the Summary modal and clears the workspace main area back to the Ready state.

"Ignored" in the stats counts files the user set to `Ignore` action during the scan.

```html
<!--
  ── Completed ─────────────────────────────────────────────────────────────────

  ┌─ Sync Complete — Work Docs ─────────────────────────────────────────────┐
  │                                                                          │
  │  Duration:          3m 42s                                               │
  │  Files copied:     12,450                                                │
  │  Files deleted:       312                                                │
  │  Files ignored:         5                                                │
  │  Conflicts resolved:    2                                                │
  │  Errors:                0                                                │
  │                                                                          │
  │                                           [View Log]   [Done]           │
  └──────────────────────────────────────────────────────────────────────────┘

  ── Completed with Errors ──────────────────────────────────────────────────────

  ┌─ Sync Complete (with errors) — Work Docs ───────────────────────────────┐
  │                                                                          │
  │  Duration:          3m 55s                                               │
  │  Files copied:     12,381                                                │
  │  Files deleted:       310                                                │
  │  Files ignored:         5                                                │
  │  Conflicts resolved:    2                                                │
  │  Errors:               69  [View 69 failed files →]                     │
  │                                                                          │
  │  Some files could not be synced. See the log for details.               │
  │                                                                          │
  │                                           [View Log]   [Done]           │
  └──────────────────────────────────────────────────────────────────────────┘

  ── Stopped ────────────────────────────────────────────────────────────────────

  ┌─ Sync Stopped — Work Docs ──────────────────────────────────────────────┐
  │                                                                          │
  │  Stopped after completing 7,471 of 12,450 files.                        │
  │                                                                          │
  │  Duration:          2m 01s                                               │
  │  Files copied:      7,469                                                │
  │  Files deleted:         2                                                │
  │  Files ignored:         0                                                │
  │  Conflicts resolved:    0                                                │
  │  Errors:                0                                                │
  │                                                                          │
  │                                           [View Log]   [Done]           │
  └──────────────────────────────────────────────────────────────────────────┘
-->
```

---

### 3g. History

Lists past sync runs for the current catalog. Reachable from the top bar at any time (including during a scan review, but not while a sync is actively running). Selecting a row opens the Log Viewer for that run.

```html
<!--
  ┌─ History — Work Docs ───────────────────────────────────────────────────┐
  │                                                                          │
  │  ┌──────────────────────────────────────────────────────────────────┐   │
  │  │  Started               Status                    Files   Errors  │   │
  │  ├──────────────────────────────────────────────────────────────────┤   │
  │  │  2026-06-21 14:30:00   Complete                 12,762       0  │   │
  │  │  2026-06-20 09:15:42   Stopped (7,471/12,450)    7,471       0  │   │
  │  │  2026-06-18 11:00:03   Complete (with errors)   12,100      69  │   │
  │  │  ...                                                              │   │
  │  └──────────────────────────────────────────────────────────────────┘   │
  │                                                                          │
  │                                                          [Close]         │
  └──────────────────────────────────────────────────────────────────────────┘
-->
```

---

### 3h. Log Viewer

Timestamped activity log for one sync run. Reached from the Summary modal's [View Log] or from the History modal. Uses virtual scrolling — only visible rows are rendered, so logs with thousands of entries stay responsive.

```html
<!--
  ┌─ Sync Log — Work Docs — 2026-06-21 14:30:00 ───────────────────────────┐
  │  Status: Complete (12,762 files)                                         │
  │                                                                          │
  │  ┌──────────────────────────────────────────────────────────────────┐   │
  │  │  Time         Action             File Path                       │   │
  │  ├──────────────────────────────────────────────────────────────────┤   │
  │  │  14:30:01     copy_to_dest       docs/report.docx                │   │
  │  │  14:30:03     delete_dest        docs/old-draft.docx             │   │
  │  │  14:30:05     copy_to_dest  ⚐    docs/budget.xlsx                │   │
  │  │  14:30:06     ignored            docs/scratch.txt                │   │
  │  │  14:30:07     error              docs/locked-file.docx           │   │
  │  │  ...  (virtual scroll — rows rendered on demand)                 │   │
  │  └──────────────────────────────────────────────────────────────────┘   │
  │  ⚐ = was a conflict, resolved to this action                            │
  │                                                          [Close]         │
  └──────────────────────────────────────────────────────────────────────────┘
-->
```

`action` values from `sync_log_entry`: `copy_to_dest` | `copy_to_source` | `delete_dest` | `delete_source` | `ignored` | `error`. Rows with `was_conflict = 1` are marked (⚐) — a conflict resolved to whichever action the user chose.
