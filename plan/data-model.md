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
        text comparison_strategy
        text sync_mode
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
    }

    FILTER_RULE {
        integer id PK
        integer catalog_id FK
        text pattern
        text mode
        integer sort_order
    }

    GLOBAL_EXCLUDE_RULE {
        integer id PK
        text pattern
        text description
        integer enabled
        integer sort_order
    }

    FILE_STATE {
        integer id PK
        integer catalog_id FK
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
    }

    SYNC_LOG_ENTRY {
        integer id PK
        integer sync_log_id FK
        datetime timestamp
        text action
        text file_path
        text detail
    }

    CATALOG ||--o{ SYNC_PAIR : "has"
    CATALOG ||--o{ FILTER_RULE : "has"
    CATALOG ||--o{ FILE_STATE : "tracks"
    CATALOG ||--o{ SYNC_LOG : "produces"
    SYNC_LOG ||--o{ SYNC_LOG_ENTRY : "contains"
    GLOBAL_EXCLUDE_RULE }o--o{ CATALOG : "applied to all"
```

---

## Table Descriptions

### `catalog`

Top-level record for a named sync job.

- `comparison_strategy`: `size` | `modified_date` | `checksum`
- `sync_mode`: `one_way_source` | `one_way_dest` | `two_way`

### `sync_pair`

A source + destination pair within a catalog. A catalog may have multiple pairs.

- `source_type` / `destination_type`: `local` | `external` | `network` | `s3` | `gdrive` | `dropbox`
- `source_path` / `destination_path`: filesystem path or cloud path/identifier

### `filter_rule`

Catalog-level include or exclude rules. Patterns use glob syntax (`*`, `?`, `**`) matched against the relative path of each file.

- `pattern`: glob pattern (e.g., `**/*.tmp`, `**/node_modules/**`, `*.jpg`)
- `mode`: `include` | `exclude`
- `sort_order`: evaluation order (excludes are applied before includes regardless of order)

### `global_exclude_rule`

Application-wide exclude patterns applied before any catalog-level filters. A file matching any enabled global rule is silently skipped for all sync jobs.

- `pattern`: glob pattern (same syntax as `filter_rule`)
- `description`: human-readable label (e.g., `"macOS folder metadata"`)
- `enabled`: `1` (active) | `0` (disabled without deleting)
- `sort_order`: display order in the Settings screen

### `file_state`

Snapshot of a file's state at the time of the last successful sync. Used for conflict detection.

- `side`: `source` | `destination`
- `relative_path`: path relative to the sync root, used to match source and destination entries

### `sync_log`

Summary record created for each sync run.

### `sync_log_entry`

One record per file action taken during a sync run.

- `action`: `copy_to_dest` | `copy_to_source` | `delete_dest` | `delete_source` | `conflict_skipped` | `conflict_kept_source` | `conflict_kept_dest`
