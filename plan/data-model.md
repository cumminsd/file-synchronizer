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

    SYNC_PAIR {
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
        integer sync_pair_id FK "nullable; NULL = global"
        text mode
        text pattern
        text kind
        text description
        integer enabled
        integer sort_order
    }

    FILE_STATE {
        integer id PK
        integer sync_pair_id FK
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
        integer files_skipped
        integer files_conflicted
        integer files_errored
    }

    SYNC_LOG_ENTRY {
        integer id PK
        integer sync_log_id FK
        integer sync_pair_id FK
        datetime timestamp
        text action
        text file_path
        text detail
    }

    PREVIEW_ITEM {
        integer id PK
        text preview_id
        integer sync_pair_id FK
        text relative_path
        text status
        text direction
        integer size_bytes
        datetime source_modified
        datetime destination_modified
        text detail
    }

    SCHEMA_MIGRATIONS {
        integer version PK
        datetime applied_at
    }

    CATALOG ||--o{ SYNC_PAIR : "has"
    CATALOG ||--o{ SYNC_LOG : "produces"
    SYNC_PAIR ||--o{ FILTER_RULE : "has (pair-scoped)"
    SYNC_PAIR ||--o{ FILE_STATE : "tracks state for"
    SYNC_PAIR ||--o{ SYNC_LOG_ENTRY : "records actions for"
    SYNC_PAIR ||--o{ PREVIEW_ITEM : "previews diffs for"
    SYNC_LOG ||--o{ SYNC_LOG_ENTRY : "contains"
```

> `filter_rule` holds both pair-scoped rules (`sync_pair_id` set) and application-wide global
> rules (`sync_pair_id` NULL). Global rules are not a separate entity — they are filter rules
> with no pair, applied to every pair of every catalog.

---

## Table Descriptions

### `catalog`

Top-level record for a named sync job.

- `sync_mode`: `one_way_source` | `one_way_dest` | `two_way`
- `case_sensitivity`: `sensitive` | `insensitive` (default `sensitive`). Governs both glob/exclude matching and source-to-destination path identity (whether `Foo.txt` and `foo.txt` are treated as the same file). Set to `insensitive` when syncing to a case-insensitive destination such as a Windows volume or a default macOS external drive.

### `sync_pair`

A source + destination pair within a catalog. A catalog may have multiple pairs, each with its own comparison strategy and filter set.

- `source_type` / `destination_type`: `local` | `external` | `network` | `s3` | `gdrive` | `dropbox`
- `source_path` / `destination_path`: filesystem path or stable cloud identifier (e.g. Google Drive folder ID, S3 bucket+prefix). Cloud paths are set via the in-app folder picker and stored as provider-stable identifiers, not display names.
- `comparison_strategy`: `size_and_date` | `checksum`. Per pair, so a photo-backup pair can use `size_and_date` while a source-code pair in the same catalog uses `checksum`.

### `filter_rule`

Include or exclude rules — **one table for both pair-scoped filters and application-wide global excludes.** They are the same concept (a scoped pattern rule); scope is an attribute, not a separate entity. Patterns use glob syntax (`*`, `?`, `**`) matched against the relative path of each file.

- `sync_pair_id`: foreign key to `sync_pair.id`, **nullable**. When set, the rule applies only to that pair. When `NULL`, the rule is **global** — applied to every pair of every catalog.
- `mode`: `include` | `exclude`. **Global rules (`sync_pair_id IS NULL`) must be `exclude`** — enforced by a CHECK constraint (`sync_pair_id IS NULL ⇒ mode = 'exclude'`); there is no "global include."
- `pattern`: glob pattern (e.g., `**/*.tmp`, `**/node_modules`, `/temp/*`)
- `kind`: `dir_anywhere` | `glob` | `anchored_path`. Controls both how the pattern is matched and whether directory traversal can be pruned:
  - `dir_anywhere` — matches a directory name at any depth (e.g. `node_modules`). The traversal engine skips the entire subtree without descending (`SkipDir`).
  - `glob` — a floating file pattern matched against each entry's name (e.g. `**/*.tmp`). Evaluated per file; cannot prune directories.
  - `anchored_path` — a path anchored to the sync root with a leading `/` (e.g. `/temp/*`). Directory entries are pruned; file entries are skipped individually.
  - The `kind` is set explicitly — not inferred from pattern syntax — to keep behavior predictable and avoid the ambiguity of a token like `node_modules` being treated as either a directory name or a file pattern.
- `description`: optional human-readable label (e.g., `"macOS folder metadata"`). Available to all rules, not just global ones.
- `enabled`: `1` (active) | `0` (disabled without deleting). Lets a user toggle any rule — global or pair — off without losing it.
- `sort_order`: evaluation/display order. Within a pair's effective rule set, excludes are applied before includes regardless of order; global excludes are applied before any pair-level rule.

**Seeding.** The default OS-artifact excludes (`**/.DS_Store`, `**/Thumbs.db`, `**/.git/**`, `**/.Trash/**`, `**/desktop.ini`) are seeded on first launch as global rows (`sync_pair_id = NULL`, `mode = exclude`) and are editable.

### `file_state`

Snapshot of a file's state at the time of the last successful sync. Used for conflict detection and delete safety.

- `sync_pair_id`: foreign key to `sync_pair.id`. Records are scoped to a specific pair, not just a catalog. The uniqueness constraint is `(sync_pair_id, side, relative_path)`.
- `side`: `source` | `destination`
- `relative_path`: path relative to the sync root, normalized to NFC, used to match source and destination entries
- `size_bytes` and `last_modified` are always stored regardless of comparison strategy.
- `checksum`: stored only when the pair's `comparison_strategy` is `checksum`, or when the storage adapter provides a server-side hash at no extra cost. Under the `size_and_date` strategy this column is NULL.

**Delete safety (C5).** A file is eligible for deletion on the destination only if a `file_state` record proves it existed at the last sync and is now absent from the authoritative side. On a first sync (no prior state), destination-only files are reported in the preview as "destination-only" and left untouched by default. Exclude filters also scope deletes: any file that does not pass the active filter set is invisible to delete logic regardless of what `file_state` contains.

### `sync_log`

Summary record created for each sync run. Pruning policy: the last 50 runs per catalog are retained by default (configurable in Settings). Pruning occurs at app start and cascades to `sync_log_entry` rows.

- `status`: `completed` | `completed_with_errors` | `stopped` | `errored`
  - `completed` — all files processed without error
  - `completed_with_errors` — run finished but one or more per-file operations failed (`files_errored > 0`)
  - `stopped` — user requested a graceful stop before all files were processed
  - `errored` — a fatal setup or infrastructure failure prevented the run from starting or continuing
- `files_errored`: count of per-file operation failures encountered during the run

### `sync_log_entry`

One record per file action taken during a sync run.

- `sync_pair_id`: foreign key to `sync_pair.id`. Attributes each entry to the specific pair that produced it. A catalog-level `sync_log` aggregates totals across all its pairs; per-pair detail lives here.
- `action`: `copy_to_dest` | `copy_to_source` | `delete_dest` | `delete_source` | `conflict_skipped` | `conflict_kept_source` | `conflict_kept_dest` | `error`
  - `error` — a per-file operation failure (permission denied, disk full, network drop, etc.). The `detail` column carries the error message and any relevant context. The engine records this entry, increments `sync_log.files_errored`, and proceeds to the next file — errors are never silently swallowed.

### `preview_item`

Staging table populated by `RunPreview`. Persists the full diff set so that `ExecuteSync` can stream items from the database rather than receiving a large in-memory object, and so the UI can paginate results for virtual scrolling.

- `preview_id`: opaque identifier for the preview session (e.g. a UUID). All rows for a single preview run share this value; it is passed to `ExecuteSync` to retrieve the planned actions.
- `sync_pair_id`: the pair this diff item belongs to
- `relative_path`: path relative to the sync root
- `status`: the planned action classification (e.g. `copy_to_dest`, `copy_to_source`, `delete_dest`, `delete_source`, `conflict`, `destination_only`, `no_change`)
- `direction`: human-readable direction label for display (e.g. `source → destination`)
- `size_bytes`: file size at preview time (used for byte-total estimates in the summary)
- `source_modified` / `destination_modified`: modification timestamps captured at preview time
- `detail`: optional context (e.g. conflict reason, skip reason)

Preview rows are transient. They are deleted when a sync completes, is stopped, or a new preview replaces the previous one for the same catalog.

### `schema_migrations`

Tracks applied database migrations. Migrations are forward-only, numbered sequentially, and applied at startup before the app handles any request. A migration failure is fatal — the process stops rather than starting with a partially migrated schema.

- `version`: integer migration number (monotonically increasing)
- `applied_at`: timestamp when the migration was successfully applied
