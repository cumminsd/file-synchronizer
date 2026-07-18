# Data Model

All application state is stored in a single local SQLite database (`app.db`).

---

## Entity Relationship Diagram

```mermaid
erDiagram
    CATALOG {
        integer id PK
        text name
        text description
        text sync_mode
        text case_sensitivity
        datetime created_at
        datetime updated_at
    }

    MAPPING {
        integer id PK
        integer catalog_id FK
        text source_type
        text source_path
        text destination_type
        text destination_path
        text comparison_strategy
    }

    FILTER_RULE {
        integer id PK
        integer mapping_id FK "nullable; NULL = catalog-level or app-level"
        text mode
        text pattern
        text kind
        text description
        integer enabled
        integer sort_order
    }

    FILE_STATE {
        integer id PK
        integer mapping_id FK
        text relative_path
        text side
        integer size_bytes
        datetime last_modified
        text checksum
        datetime synced_at
    }

    SYNC_LOG {
        integer id PK
        integer catalog_id FK
        datetime started_at
        datetime finished_at
        text status
        integer files_copied
        integer files_deleted
        integer files_ignored
        integer files_conflicted
        integer files_errored
    }

    SYNC_LOG_ENTRY {
        integer id PK
        integer sync_log_id FK
        integer mapping_id FK
        datetime timestamp
        text action
        integer was_conflict
        text file_path
        text detail
    }

    PREVIEW_ITEM {
        integer id PK
        text preview_id
        integer mapping_id FK
        text relative_path
        text status
        text proposed_action
        text chosen_action
        integer size_bytes
        datetime source_modified
        datetime destination_modified
        text detail
    }

    SCHEMA_MIGRATIONS {
        integer version PK
        datetime applied_at
    }

    CATALOG ||--o{ MAPPING : "has"
    CATALOG ||--o{ SYNC_LOG : "produces"
    MAPPING ||--o{ FILTER_RULE : "has (mapping-scoped)"
    MAPPING ||--o{ FILE_STATE : "tracks state for"
    MAPPING ||--o{ SYNC_LOG_ENTRY : "records actions for"
    MAPPING ||--o{ PREVIEW_ITEM : "previews diffs for"
    SYNC_LOG ||--o{ SYNC_LOG_ENTRY : "contains"
```

> `filter_rule` holds both mapping-scoped rules (`mapping_id` set) and catalog-wide
> rules (`mapping_id` NULL). Catalog-level rules are not a separate entity — they are filter rules
> with no mapping, applied to every mapping of every catalog.

---

## Table Descriptions

### `catalog`

Top-level record for a named sync job.

- `sync_mode`: `one_way_source` | `one_way_dest` | `two_way`
- `case_sensitivity`: `sensitive` | `insensitive` (default `sensitive`). Governs both glob/exclude matching and source-to-destination path identity (whether `Foo.txt` and `foo.txt` are treated as the same file). Set to `insensitive` when syncing to a case-insensitive destination such as a Windows volume or a default macOS external drive.

### `mapping`

A source + destination mapping within a catalog. A catalog may have multiple mappings, each with its own comparison strategy and filter set.

- `source_type` / `destination_type`: `local` | `external` | `network` | `s3` | `gdrive` | `dropbox`
- `source_path` / `destination_path`: filesystem path or stable cloud identifier (e.g. Google Drive folder ID, S3 bucket+prefix). Cloud paths are set via the in-app folder picker and stored as provider-stable identifiers, not display names.
- `comparison_strategy`: `size_and_date` | `checksum`. Per mapping, so a photo-backup mapping can use `size_and_date` while a source-code mapping in the same catalog uses `checksum`.

### `filter_rule`

Include or exclude rules — **one table for both mapping-scoped filters and catalog-level excludes.** They are the same concept (a scoped pattern rule); scope is an attribute, not a separate entity. Patterns use glob syntax (`*`, `?`, `**`) matched against the relative path of each file.

- `mapping_id`: foreign key to `mapping.id`, **nullable**. When set, the rule applies only to that mapping. When `NULL`, the rule is **catalog-level** — applied to every mapping of a specific catalog.
- `mode`: `include` | `exclude`. **Catalog-level rules (`mapping_id IS NULL`) must be `exclude`** — enforced by a CHECK constraint (`mapping_id IS NULL ⇒ mode = 'exclude'`); there is no "catalog-level include."
- `pattern`: glob pattern (e.g., `**/*.tmp`, `**/node_modules`, `/temp/*`)
- `kind`: `dir_anywhere` | `glob` | `anchored_path`. Controls both how the pattern is matched and whether directory traversal can be pruned:
  - `dir_anywhere` — matches a directory name at any depth (e.g. `node_modules`). The traversal engine skips the entire subtree without descending (`SkipDir`).
  - `glob` — a floating file pattern matched against each entry's name (e.g. `**/*.tmp`). Evaluated per file; cannot prune directories.
  - `anchored_path` — a path anchored to the sync root with a leading `/` (e.g. `/temp/*`). Directory entries are pruned; file entries are skipped individually.
  - The `kind` is set explicitly — not inferred from pattern syntax — to keep behavior predictable and avoid the ambiguity of a token like `node_modules` being treated as either a directory name or a file pattern.
- `description`: optional human-readable label (e.g., `"macOS folder metadata"`). Available to all rules, not just catalog-level ones.
- `enabled`: `1` (active) | `0` (disabled without deleting). Lets a user toggle any rule — catalog-level or mapping — off without losing it.
- `sort_order`: evaluation/display order. Within a mapping's effective rule set, excludes are applied before includes regardless of order; catalog-level excludes are applied before any mapping-level rule.

**Seeding.** The default OS-artifact excludes (`**/.DS_Store`, `**/Thumbs.db`, `**/.git/**`, `**/.Trash/**`, `**/desktop.ini`) are seeded on first launch as catalog-level rows (`mapping_id = NULL`, `mode = exclude`) and are editable.

### `file_state`

Snapshot of a file's state at the time of the last successful sync. Used for conflict detection and delete safety.

- `mapping_id`: foreign key to `mapping.id`. Records are scoped to a specific mapping, not just a catalog. The uniqueness constraint is `(mapping_id, side, relative_path)`.
- `side`: `source` | `destination`
- `relative_path`: path relative to the sync root, normalized to NFC, used to match source and destination entries
- `size_bytes` and `last_modified` are always stored regardless of comparison strategy.
- `checksum`: stored only when the mapping's `comparison_strategy` is `checksum`, or when the storage adapter provides a server-side hash at no extra cost. Under the `size_and_date` strategy this column is NULL.

**Delete safety (C5).** A file is eligible for deletion on the destination only if a `file_state` record proves it existed at the last sync and is now absent from the authoritative side. On a first sync (no prior state), destination-only files are reported in the preview as "destination-only" and left untouched by default. Exclude filters also scope deletes: any file that does not pass the active filter set is invisible to delete logic regardless of what `file_state` contains.

### `sync_log`

Summary record created for each sync run. Pruning policy: the last 50 runs per catalog are retained by default (configurable in Settings). Pruning occurs at app start and cascades to `sync_log_entry` rows.

- `status`: `completed` | `completed_with_errors` | `stopped` | `errored`
  - `completed` — all files processed without error
  - `completed_with_errors` — run finished but one or more per-file operations failed (`files_errored > 0`)
  - `stopped` — user requested a graceful stop before all files were processed
  - `errored` — a fatal setup or infrastructure failure prevented the run from starting or continuing
- `files_ignored`: count of files the user set to `Ignore` during the scan (skipped for this run only)
- `files_errored`: count of per-file operation failures encountered during the run

### `sync_log_entry`

One record per file action taken during a sync run.

- `mapping_id`: foreign key to `mapping.id`. Attributes each entry to the specific mapping that produced it. A catalog-level `sync_log` aggregates totals across all its mappings; per-mapping detail lives here.
- `action`: `copy_to_dest` | `copy_to_source` | `delete_dest` | `delete_source` | `ignored` | `error`. This is the **chosen** action that was actually executed (R6) — conflict resolutions collapse into ordinary actions (a conflict resolved "keep source" is logged as `copy_to_source`, "keep dest" as `copy_to_dest`, "skip" as `ignored`).
  - `ignored` — the file was in scope and changed, but the user chose `Ignore` for this run; no copy or delete occurred.
  - `error` — a per-file operation failure (permission denied, disk full, network drop, etc.). The `detail` column carries the error message and any relevant context. The engine records this entry, increments `sync_log.files_errored`, and proceeds to the next file — errors are never silently swallowed.
- `was_conflict`: `1` if this file was flagged as a two-way conflict at scan time (so history can show "you resolved a conflict as ←Source"), else `0`.

### `preview_item`

Staging table populated by `RunPreview`. Persists **every in-scope file** — actionable rows *and* unchanged (`no_change`) rows — so that `ExecuteSync` can stream items from the database rather than receiving a large in-memory object, the UI can paginate for virtual scrolling, and the "All (incl. unchanged)" filter (features §8) can list unchanged files. **Only in-scope files are stored**: files removed by a catalog-level exclude, a mapping exclude, or a non-matching include allowlist are never enumerated or persisted (excluded directories are pruned during the walk). Because it is disk-backed and read back by pagination, memory stays bounded; insert volume and table size scale with the **in-scope** file count (not total files on disk) and are pruned when the sync completes or a new scan replaces it (R10).

- `preview_id`: opaque identifier for the preview session (e.g. a UUID). All rows for a single preview run share this value; it is passed to `ExecuteSync` to retrieve the planned actions.
- `mapping_id`: the mapping this diff item belongs to
- `relative_path`: path relative to the sync root
- `status`: the diff classification, used for the scan filters — `different` | `new` | `deleted` | `conflict` | `destination_only` | `no_change`. Rows with `no_change` carry `chosen_action = ignore` and exist only to support the "All (incl. unchanged)" view.
- `proposed_action`: the action the engine computed from the mapping's `sync_mode` and comparison — `copy_to_dest` | `copy_to_source` | `delete_dest` | `delete_source` | `ignore` | `decide` (`decide` for an unresolved conflict)
- `chosen_action`: the action that will actually run — defaults to `proposed_action`, overwritten when the user edits the row or resolves a conflict in the scan results (R6). `ExecuteSync` reads `chosen_action`.
- `size_bytes`: file size at preview time (used for byte-total estimates in the summary)
- `source_modified` / `destination_modified`: modification timestamps captured at preview time
- `detail`: optional context (e.g. conflict reason)

Preview rows are transient. They are deleted when a sync completes, is stopped, or a new preview replaces the previous one for the same catalog. A row whose `chosen_action` is `ignore` is not executed; a row flagged `conflict`/`decide` that the user never resolves blocks `Sync` until resolved (or set to `ignore`).

### `schema_migrations`

Tracks applied database migrations. Migrations are forward-only, numbered sequentially, and applied at startup before the app handles any request. A migration failure is fatal — the process stops rather than starting with a partially migrated schema.

- `version`: integer migration number (monotonically increasing)
- `applied_at`: timestamp when the migration was successfully applied
