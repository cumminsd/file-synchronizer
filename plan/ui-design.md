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

<div style="border: 1px solid #ccc; padding: 16px; border-radius: 8px; font-family: sans-serif;">
  <div style="display: flex; justify-content: space-between; border-bottom: 1px solid #eee; padding-bottom: 8px; margin-bottom: 16px;">
    <div>
      <select><option>Work Docs</option></select>
      <button>Edit Catalog</button>
      <button>Settings</button>
      <button>History</button>
      <button>+ New Catalog</button>
    </div>
    <button>Toggle Theme</button>
  </div>
  <div style="display: flex; gap: 16px;">
    <div style="width: 30%; border-right: 1px solid #eee; padding-right: 16px;">
      <h3 style="margin-top: 0;">MAPPINGS</h3>
      <div style="margin-bottom: 16px;">
        <div><input type="checkbox" checked> <strong>/Users/me/Docs</strong></div>
        <div style="padding-left: 20px; color: #666;">→ /Vol/Backup</div>
        <div style="padding-left: 20px; color: #666; font-size: 0.9em;">Size & Date <button>Edit</button></div>
      </div>
      <div style="margin-bottom: 16px;">
        <div><input type="checkbox" checked> <strong>/Users/me/Photos</strong></div>
        <div style="padding-left: 20px; color: #666;">→ storage://photos</div>
        <div style="padding-left: 20px; color: #666; font-size: 0.9em;">Checksum <button>Edit</button></div>
      </div>
      <button>+ Add Mapping</button>
    </div>
    <div style="width: 70%; display: flex; flex-direction: column; align-items: center; justify-content: center;">
      <p>Ready to sync — 2 mappings selected</p>
      <button style="padding: 8px 16px; font-size: 1.1em;">Scan</button>
    </div>
  </div>
</div>

---

## 2. Scan Results (Editable Change List)

The editable reconciliation view — the heart of the app. Replaces the main area after a scan completes. The user reviews the proposed changes, overrides individual file actions as needed, then clicks [Sync].

**Filters** — a category filter (default **Changes**) plus a **path/filename search box**; the two compose. Categories: **Changes** (default — all pending actions), **All (incl. unchanged)** (every in-scope file, including unchanged/in-sync), **New**, **Modified**, **Deleted**, **Conflicts**, **Ignored**. The list only ever contains **in-scope** files — anything removed by a catalog-level/mapping exclude or a non-matching include is never shown, even here. The header shows the count for the active filter and total bytes.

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

<div style="border: 1px solid #ccc; padding: 16px; border-radius: 8px; font-family: sans-serif;">
  <div style="display: flex; justify-content: space-between; margin-bottom: 16px;">
    <div><strong>Catalog:</strong> Work Docs &nbsp;&nbsp; <strong>Mode:</strong> Two-Way</div>
  </div>
  <div style="display: flex; gap: 8px; margin-bottom: 8px; border-bottom: 1px solid #eee; padding-bottom: 8px;">
    <button style="font-weight: bold;">Changes</button>
    <button>All (incl. unchanged)</button>
    <button>New</button>
    <button>Modified</button>
    <button>Deleted</button>
    <button>Conflicts</button>
    <button>Ignored</button>
  </div>
  <div style="display: flex; justify-content: space-between; margin-bottom: 16px;">
    <input type="text" placeholder="search path/filename..." style="width: 300px;">
    <span>Showing 12,762 changes · 4.2 GB</span>
  </div>
  <table style="width: 100%; border-collapse: collapse; text-align: left;">
    <tr style="border-bottom: 2px solid #ccc;">
      <th><input type="checkbox"></th>
      <th>Status</th>
      <th>File Path</th>
      <th>Size</th>
      <th>Action</th>
    </tr>
    <tr style="background: #f9f9f9;"><td colspan="5"><strong>▼ Mapping 1:</strong> /Users/me/Docs → /Vol/Backup/Docs (Size & Date)</td></tr>
    <tr>
      <td><input type="checkbox"></td>
      <td>↔ Different</td>
      <td>docs/report.docx</td>
      <td>1.2MB</td>
      <td><select><option>-&gt; Dest</option></select></td>
    </tr>
    <tr>
      <td><input type="checkbox"></td>
      <td>+ New</td>
      <td>docs/notes.txt</td>
      <td>4KB</td>
      <td><select><option>-&gt; Dest</option></select></td>
    </tr>
    <tr>
      <td><input type="checkbox"></td>
      <td>- Deleted</td>
      <td>docs/old-draft.docx</td>
      <td>800KB</td>
      <td><select><option>Delete</option></select> ⚑</td>
    </tr>
    <tr>
      <td><input type="checkbox"></td>
      <td>⚠ Conflict</td>
      <td>docs/budget.xlsx</td>
      <td>200KB</td>
      <td><select><option>Decide...</option></select></td>
    </tr>
    <tr style="background: #f9f9f9;"><td colspan="5"><strong>▼ Mapping 2:</strong> /Users/me/Photos → storage://photos (Checksum)</td></tr>
    <tr>
      <td><input type="checkbox"></td>
      <td>+ New</td>
      <td>2026/IMG_4201.jpg</td>
      <td>3.8MB</td>
      <td><select><option>-&gt; Dest</option></select></td>
    </tr>
  </table>
  <div style="margin-top: 8px; font-size: 0.9em; color: #666;">⚑ = action deviates from sync_mode default</div>
  <div style="margin-top: 16px; background: #eef; padding: 12px; display: flex; justify-content: space-between; align-items: center;">
    <div><strong>3 rows selected</strong> &nbsp;&nbsp; Apply to all: <select><option>-&gt; Dest</option></select> <button>Apply</button> <button>Deselect</button></div>
    <div><button>Cancel Scan</button> <button style="font-weight: bold;">Sync</button></div>
  </div>
</div>

---

## 3. Modals

### 3a. Edit Catalog

Edits catalog-level settings. Sync Mode sets the default proposed action for each scan row; per-file overrides in the change list may deviate from it.

<div style="border: 1px solid #ccc; padding: 16px; border-radius: 8px; font-family: sans-serif; max-width: 500px;">
  <h3 style="margin-top: 0; border-bottom: 1px solid #eee; padding-bottom: 8px;">Edit Catalog</h3>
  <div style="margin-bottom: 12px;">
    <label style="display: inline-block; width: 120px;">Name:</label>
    <input type="text" value="Work Docs" style="width: 250px;">
  </div>
  <div style="margin-bottom: 12px;">
    <label style="display: inline-block; width: 120px;">Description:</label>
    <input type="text" style="width: 250px;">
  </div>
  <div style="margin-bottom: 12px;">
    <label style="display: inline-block; width: 120px; vertical-align: top;">Sync Mode:</label>
    <div style="display: inline-block;">
      <div><input type="radio" checked> One-Way (Source → Dest)</div>
      <div><input type="radio"> One-Way (Dest → Source)</div>
      <div><input type="radio"> Two-Way</div>
    </div>
  </div>
  <div style="margin-bottom: 24px;">
    <label style="display: inline-block; width: 120px; vertical-align: top;">Case Sensitivity:</label>
    <div style="display: inline-block;">
      <div><input type="radio" checked> Sensitive (default)</div>
      <div><input type="radio"> Insensitive</div>
    </div>
  </div>
  <div style="text-align: right;">
    <button>Cancel</button> <button style="font-weight: bold;">Save</button>
  </div>
</div>

`sync_mode` values stored: `one_way_source` | `one_way_dest` | `two_way`. `case_sensitivity` values stored: `sensitive` | `insensitive`.

---

### 3b. Edit Mapping / New Mapping

Same modal; New opens empty. Sectioned to stay scannable at any mapping complexity. Scroll within the modal when the filters list is long.

**ENDPOINTS** — Source and Destination each have a type dropdown (`local` | `external` | `network` | `s3` | `gdrive` | `dropbox`), a path/identifier field, and a [Browse...] button. For `local`, `external`, and `network` types [Browse...] opens the native OS folder picker. For `s3`, `gdrive`, and `dropbox` types [Browse...] opens the built-in cloud folder picker (credentials or OAuth must be configured first); the provider's stable identifier (Google Drive folder ID, S3 bucket+prefix, Dropbox path) is stored in `mapping.source_path` / `destination_path`, not the display name.

**COMPARISON** — radio buttons for the mapping's `comparison_strategy`. When the user selects `Size & Date` for a mapping with an S3 endpoint, a notice is shown inline: "S3's LastModified is upload time and is unreliable for date comparison. This mapping will compare by size only. Switch to Checksum for certainty."

**FILTERS (this mapping).** Two sub-lists: **Excludes** and **Includes**. Each row has a Type selector, the pattern or path, an optional description field, and an enabled checkbox. The filter area scrolls within the modal if the lists grow long. Catalog-level excludes (managed in the Catalog modal) also apply to every mapping and are not listed here.

- **Excludes** remove files from scope.
- **Includes** are an optional **allowlist**: leave the Includes list **empty to sync everything** (the implicit default — there is no literal `**/*` row). Add includes only to restrict the mapping to matching files (e.g. `**/*.jpg` for a photos mapping). When any include is present, only files matching an include are in scope. **Excludes always win over includes.**

<div style="border: 1px solid #ccc; padding: 16px; border-radius: 8px; font-family: sans-serif; max-width: 700px;">
  <h3 style="margin-top: 0; border-bottom: 1px solid #eee; padding-bottom: 8px;">Edit Mapping</h3>
  
  <h4>ENDPOINTS</h4>
  <div style="margin-bottom: 8px;">
    <strong>Source:</strong> <select><option>local</option></select>
    <input type="text" value="/Users/me/Photos" style="width: 300px;">
    <button>Browse</button>
  </div>
  <div style="margin-bottom: 24px;">
    <strong>Destination:</strong> <select><option>cloud object store</option></select>
    <input type="text" value="storage://bucket/photos" style="width: 300px;">
    <button>Browse</button>
  </div>

  <h4>COMPARISON</h4>
  <div style="margin-bottom: 24px;">
    <input type="radio" checked> Size & Date &nbsp;&nbsp;&nbsp;
    <input type="radio"> Checksum
  </div>

  <h4>EXCLUDES (this mapping)</h4>
  <table style="width: 100%; border-collapse: collapse; margin-bottom: 8px; text-align: left;">
    <tr style="border-bottom: 1px solid #ccc;"><th>En</th><th>Type</th><th>Pattern / Path</th><th>Description</th></tr>
    <tr>
      <td><input type="checkbox" checked></td>
      <td><select><option>Exclude a folder</option></select></td>
      <td>node_modules</td>
      <td><input type="text"></td>
    </tr>
    <tr>
      <td><input type="checkbox" checked></td>
      <td><select><option>Exclude by pattern</option></select></td>
      <td>**/*.tmp</td>
      <td><input type="text"></td>
    </tr>
  </table>
  <button style="margin-bottom: 24px;">+ Add exclude</button>

  <h4>INCLUDES (this mapping) — optional allowlist</h4>
  <table style="width: 100%; border-collapse: collapse; margin-bottom: 8px; text-align: left;">
    <tr style="border-bottom: 1px solid #ccc;"><th>En</th><th>Type</th><th>Pattern / Path</th><th>Description</th></tr>
    <tr>
      <td><input type="checkbox" checked></td>
      <td><select><option>Include by pattern</option></select></td>
      <td>**/*.jpg</td>
      <td><input type="text" value="photos"></td>
    </tr>
  </table>
  <button style="margin-bottom: 24px;">+ Add include</button>
  
  <p style="font-size: 0.9em; color: #666;">ℹ Catalog-level excludes (DS_Store, Thumbs.db, .git, etc.) also apply here. Manage them in the Catalog modal.</p>
  
  <div style="text-align: right; border-top: 1px solid #eee; padding-top: 16px;">
    <button>Cancel</button> <button style="font-weight: bold;">Save</button>
  </div>
</div>

Both excludes and includes use the same three kinds (`filter_rule.kind`):

- "...a folder" — `kind: dir_anywhere` — matches any directory with this name at any depth; excludes of this kind prune traversal.
- "...by file pattern" — `kind: glob` — matches files by glob pattern at any depth (e.g. `**/*.tmp`, `**/*.jpg`).
- "...a specific file or path" — `kind: anchored_path` — matches the exact relative path from the sync root (leading `/` anchors to root).

Catalog-level excludes (Catalog modal) are exclude-only — there is no catalog-level include, since a catalog-wide allowlist would be nonsensical.

---

### 3c. Settings

Two sections: Appearance and Sync Log Retention. (Catalog-level excludes were moved to the Catalog modal).

**Catalog-level Excludes** — catalog-wide `filter_rule` rows where `mapping_id IS NULL`. They use the same three-kind taxonomy and enable toggle as mapping-level excludes. The seeded OS-artifact defaults are shown pre-populated and are editable. Managed in the Catalog modal.

**Sync Log Retention** — configures how many sync runs to keep per catalog. Pruning runs at app start, cascading to `sync_log_entry` rows.

**Appearance** — theme selector.

<div style="border: 1px solid #ccc; padding: 16px; border-radius: 8px; font-family: sans-serif; max-width: 600px;">
  <h3 style="margin-top: 0; border-bottom: 1px solid #eee; padding-bottom: 8px;">Settings</h3>
  
  <h4>CATALOG-LEVEL EXCLUDES (in Catalog Modal)</h4>
  <p style="font-size: 0.9em; color: #666;">These rules apply to every mapping of every catalog.</p>
  <button style="margin-bottom: 8px;">+ Add Pattern</button>
  <table style="width: 100%; border-collapse: collapse; margin-bottom: 24px; text-align: left;">
    <tr style="border-bottom: 1px solid #ccc;"><th>En</th><th>Type</th><th>Pattern / Name</th><th>Description</th></tr>
    <tr><td><input type="checkbox" checked></td><td><select><option>Exclude by pattern</option></select></td><td>**/.DS_Store</td><td>macOS meta</td></tr>
    <tr><td><input type="checkbox" checked></td><td><select><option>Exclude by pattern</option></select></td><td>**/Thumbs.db</td><td>Win thumbs</td></tr>
    <tr><td><input type="checkbox" checked></td><td><select><option>Exclude a folder</option></select></td><td>.git</td><td>Git intern</td></tr>
    <tr><td><input type="checkbox" checked></td><td><select><option>Exclude a folder</option></select></td><td>.Trash</td><td>macOS trash</td></tr>
    <tr><td><input type="checkbox" checked></td><td><select><option>Exclude by pattern</option></select></td><td>**/desktop.ini</td><td>Win folder</td></tr>
    <tr><td><input type="checkbox"></td><td><select><option>Exclude by pattern</option></select></td><td>**/*.log</td><td>(disabled)</td></tr>
  </table>
  
  <h4>SYNC LOG RETENTION</h4>
  <div style="margin-bottom: 24px;">
    Keep last <input type="number" value="50" style="width: 60px;"> runs per catalog.<br>
    <span style="font-size: 0.9em; color: #666;">Older runs are removed on app start. Per-file log entries are removed along with their run.</span>
  </div>
  
  <h4>APPEARANCE</h4>
  <div style="margin-bottom: 24px;">
    Theme: <input type="radio"> Dark &nbsp; <input type="radio"> Light &nbsp; <input type="radio" checked> System (default)
  </div>
  
  <div style="text-align: right; border-top: 1px solid #eee; padding-top: 16px;">
    <button style="font-weight: bold;">Save</button>
  </div>
</div>

---

### 3d. Deletion-Safety Confirm

Shown before a sync executes when the run would delete more than the configured percentage (default 25%) of a destination's in-scope files. States the exact count and percentage. Cancelling returns to the scan results (the change list remains intact).

<div style="border: 1px solid #ccc; padding: 24px; border-radius: 8px; font-family: sans-serif; max-width: 500px; text-align: center;">
  <h3 style="color: #d9534f; margin-top: 0;">Warning: Large Number of Deletions</h3>
  <p style="font-size: 1.1em; margin: 24px 0;">This will delete <strong>4,120</strong> of 5,300 destination files (78%).</p>
  <p style="color: #666; margin-bottom: 32px;">This exceeds the deletion safety threshold (25%). Please confirm you intend to delete this many files before the sync proceeds.</p>
  <div style="display: flex; justify-content: space-between;">
    <button style="padding: 8px 16px;">Cancel</button>
    <button style="padding: 8px 16px; background: #d9534f; color: white; border: none; border-radius: 4px; font-weight: bold;">Delete and Sync</button>
  </div>
</div>

---

### 3e. Progress

Live modal during a sync run. Blocks interaction with the workspace behind it — only one sync runs at a time. Two sub-states: Running and Stopping.

Per-file errors are collected and counted without halting the run (continue-and-collect). The Errors counter increments in real time.

Clicking [Stop] transitions to the Stopping state: the current file is completed, no further files are started, and the [Stop] button becomes disabled to prevent a second click.

<div style="border: 1px solid #ccc; padding: 24px; border-radius: 8px; font-family: sans-serif; max-width: 500px;">
  <h3 style="margin-top: 0; border-bottom: 1px solid #eee; padding-bottom: 8px;">Syncing: Work Docs</h3>
  <div style="background: #eee; height: 20px; border-radius: 10px; margin: 16px 0; overflow: hidden;">
    <div style="background: #428bca; width: 60%; height: 100%;"></div>
  </div>
  <div style="text-align: right; font-weight: bold; margin-bottom: 16px;">60%</div>
  <table style="width: 100%; margin-bottom: 16px; text-align: left;">
    <tr><td>Copying:</td><td>7,470 / 12,450 files</td><td style="color: #666;">(2,980 left)</td></tr>
    <tr><td>Deleting:</td><td>0 / 312 files</td><td style="color: #666;">(312 left)</td></tr>
    <tr><td>Bytes:</td><td>2.5 GB / 4.2 GB</td><td></td></tr>
    <tr><td>Errors:</td><td colspan="2" style="color: #d9534f; font-weight: bold;">0</td></tr>
  </table>
  <div style="background: #f9f9f9; padding: 8px; border: 1px solid #eee; border-radius: 4px; margin-bottom: 16px; font-family: monospace; font-size: 0.9em;">
    Current file: docs/report.docx
  </div>
  <div style="text-align: right;">
    <button style="padding: 8px 16px; color: #d9534f;">Stop</button>
  </div>
</div>

---

### 3f. Summary

Shown on completion, completion with errors, or after a graceful stop. The heading reflects `sync_log.status`. The Errors count displays the real `files_errored` value — never hardcoded. When errors are present, the count is a link that opens the Log Viewer filtered to `error` entries.

[View Log] opens the Log Viewer modal. [Done] closes the Summary modal and clears the workspace main area back to the Ready state.

"Ignored" in the stats counts files the user set to `Ignore` action during the scan.

<div style="border: 1px solid #ccc; padding: 24px; border-radius: 8px; font-family: sans-serif; max-width: 500px;">
  <h3 style="margin-top: 0; border-bottom: 1px solid #eee; padding-bottom: 8px; color: #5cb85c;">Sync Complete — Work Docs</h3>
  <table style="width: 100%; margin: 16px 0; text-align: left;">
    <tr><td>Duration:</td><td style="font-weight: bold;">3m 42s</td></tr>
    <tr><td>Files copied:</td><td style="font-weight: bold;">12,450</td></tr>
    <tr><td>Files deleted:</td><td style="font-weight: bold;">312</td></tr>
    <tr><td>Files ignored:</td><td style="font-weight: bold;">5</td></tr>
    <tr><td>Conflicts resolved:</td><td style="font-weight: bold;">2</td></tr>
    <tr><td>Errors:</td><td style="font-weight: bold;">0</td></tr>
  </table>
  <div style="text-align: right; margin-top: 24px;">
    <button style="padding: 8px 16px;">View Log</button>
    <button style="padding: 8px 16px; font-weight: bold;">Done</button>
  </div>
</div>

---

### 3g. History

Lists past sync runs for the current catalog. Reachable from the top bar at any time (including during a scan review, but not while a sync is actively running). Selecting a row opens the Log Viewer for that run.

<div style="border: 1px solid #ccc; padding: 16px; border-radius: 8px; font-family: sans-serif; max-width: 600px;">
  <h3 style="margin-top: 0; border-bottom: 1px solid #eee; padding-bottom: 8px;">History — Work Docs</h3>
  <table style="width: 100%; border-collapse: collapse; margin-bottom: 16px; text-align: left;">
    <tr style="border-bottom: 2px solid #ccc;"><th>Started</th><th>Status</th><th>Files</th><th>Errors</th></tr>
    <tr style="border-bottom: 1px solid #eee;"><td>2026-06-21 14:30:00</td><td>Complete</td><td>12,762</td><td>0</td></tr>
    <tr style="border-bottom: 1px solid #eee;"><td>2026-06-20 09:15:42</td><td>Stopped (7,471/12,450)</td><td>7,471</td><td>0</td></tr>
    <tr style="border-bottom: 1px solid #eee;"><td>2026-06-18 11:00:03</td><td>Complete (with errors)</td><td>12,100</td><td style="color: #d9534f;">69</td></tr>
  </table>
  <div style="text-align: right;"><button>Close</button></div>
</div>

---

### 3h. Log Viewer

Timestamped activity log for one sync run. Reached from the Summary modal's [View Log] or from the History modal. Uses virtual scrolling — only visible rows are rendered, so logs with thousands of entries stay responsive.

<div style="border: 1px solid #ccc; padding: 16px; border-radius: 8px; font-family: sans-serif; max-width: 700px;">
  <h3 style="margin-top: 0; margin-bottom: 4px;">Sync Log — Work Docs</h3>
  <div style="color: #666; margin-bottom: 16px; padding-bottom: 8px; border-bottom: 1px solid #eee;">2026-06-21 14:30:00 &nbsp;•&nbsp; Complete (12,762 files)</div>
  <table style="width: 100%; border-collapse: collapse; margin-bottom: 16px; text-align: left; font-family: monospace; font-size: 0.9em;">
    <tr style="border-bottom: 2px solid #ccc;"><th>Time</th><th>Action</th><th>File Path</th></tr>
    <tr><td>14:30:01</td><td>copy_to_dest</td><td>docs/report.docx</td></tr>
    <tr><td>14:30:03</td><td>delete_dest</td><td>docs/old-draft.docx</td></tr>
    <tr><td>14:30:05</td><td>copy_to_dest ⚐</td><td>docs/budget.xlsx</td></tr>
    <tr><td>14:30:06</td><td>ignored</td><td>docs/scratch.txt</td></tr>
    <tr style="color: #d9534f;"><td>14:30:07</td><td>error</td><td>docs/locked-file.docx</td></tr>
  </table>
  <div style="font-size: 0.8em; color: #666; margin-bottom: 16px;">⚐ = was a conflict, resolved to this action</div>
  <div style="text-align: right;"><button>Close</button></div>
</div>

`action` values from `sync_log_entry`: `copy_to_dest` | `copy_to_source` | `delete_dest` | `delete_source` | `ignored` | `error`. Rows with `was_conflict = 1` are marked (⚐) — a conflict resolved to whichever action the user chose.
