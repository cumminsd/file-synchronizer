# Architecture Decision Record

> **Status: all decisions resolved and folded into the main plan docs.**
>
> This document is a **historical decision record**: it captures the architectural gaps found
> during the pre-build review of the plan, the alternatives weighed, and **why** each was
> resolved the way it was. It is **not** the live specification.
>
> The main plan docs (`data-model.md`, `architecture.md`, `features.md`, `ui-design.md`,
> `phases.md`) are **authoritative for *what* the system does**. This file records ***why***
> those choices were made. If the two ever disagree, the main docs win — and this record should
> gain a follow-up entry rather than be edited to match.

Each item below states the original problem, the decision, and the rationale. Items are grouped
Critical / Significant / Minor by how early they had to be settled (Critical = schema & ports,
built first). All are now `✅ Decided`; the checklist at the bottom tracks where each landed in
the main docs.

## Status Key

| Symbol | Meaning                                                                 |
| ------ | ----------------------------------------------------------------------- |
| ✅      | **Decided** — resolution confirmed and reflected in the main plan docs  |

---

## Critical — resolve before Phase 1 (schema & ports are built first)

### C1. Multiple sync pairs vs. data model and engine flow ✅

**Problem.** A catalog has one or more `sync_pair` rows (`features.md` §1), but `file_state`
and `sync_log_entry` have no `sync_pair_id`, and every diagram assumes a single source +
destination. With two pairs that share a relative path (e.g. both contain `docs/report.docx`),
state records collide and conflict detection compares the wrong histories.

**Decision (Decided).** Support multiple pairs in v1. Each pair is an **independent sub-sync**.

**Solution.**

- Add `sync_pair_id` (FK → `sync_pair.id`) to `file_state` and `sync_log_entry`.
- New uniqueness key for state: `(sync_pair_id, side, relative_path)`.
- A catalog sync runs its pairs **sequentially**; the preview and summary aggregate totals
  across pairs but each file row is attributed to its pair.
- **Stop** (`ctx` cancel) halts at the next file boundary regardless of which pair is active;
  the summary reports which pairs completed.
- `sync_log` remains per-run (per catalog); per-pair detail lives in `sync_log_entry`.

```mermaid
erDiagram
    SYNC_PAIR ||--o{ FILE_STATE : "tracks state for"
    SYNC_PAIR ||--o{ SYNC_LOG_ENTRY : "records actions for"
```

**Affects:** `data-model.md` (two tables + key), `architecture.md` (sync flow loops over pairs).

---

### C2. No error model ✅

**Problem.** The plan details *graceful stop* but is silent on *failure*. A failed
`CopyFile`/`DeleteFile` (permission denied, disk full, network drop, source vanished) has
nowhere to go: no `files_errored` count, no `error` entry action, no `errored` run status —
yet the Sync Summary mockup shows an "Errors: 0" line. This also violates the global
`CLAUDE.md` rule against swallowing errors / returning empty success.

**Decision (Decided).** **Continue and collect.** A per-file failure is logged; the run keeps
going and reports all errors at the end.

**Solution.**

- `sync_log`: add `files_errored INTEGER NOT NULL DEFAULT 0`.
- `sync_log.status` enum becomes: `completed` | `completed_with_errors` | `stopped` |
  `errored` (fatal/setup failure that prevented the run) .
- `sync_log_entry.action`: add `error`. The `detail` column carries the error message + context.
- The engine wraps each file op; on failure it records an `error` entry, increments
  `files_errored`, and proceeds to the next file. It never silently skips.
- A run with `files_errored > 0` ends as `completed_with_errors`.
- The Sync Summary screen shows the real `files_errored` count and links failed entries.

**Affects:** `data-model.md` (status + action enums, new column), `features.md` §9
(error reporting), `ui-design.md` (summary wiring).

---

### C3. Checksum/metadata semantics for cloud targets ✅

**Problem.** `features.md` §2 defines checksum as **SHA-256**, which no cloud provider exposes:
S3 ETag is not MD5 for multipart uploads; Google Drive exposes MD5; Dropbox uses its own
block `content_hash`. Crucially, **hashes are only comparable within the same algorithm** — a
local SHA-256 and an S3 ETag can confirm neither sameness nor difference. Likewise, S3
`LastModified` is upload time, not original mtime, and arbitrary mtimes generally can't be set
on cloud objects — so two-way + modified-date against S3 is unreliable.

**Decision (Decided).** Checksum is the **certainty-first strategy** — the option the user
reaches for when they must be *absolutely sure* whether two files differ. It uses **whatever
hashing means is available**, and **download-to-hash is the intended fallback** (not a
prohibited cost) when no common server-side algorithm exists. The size and modified-date
strategies remain the fast, metadata-only options.

**Solution.**

- Extend `StoragePort` with a capability descriptor so the engine knows what each side offers:

  ```go
  type CompareCapabilities struct {
      ModifiedTime  bool   // false for S3 (upload time only)
      ContentHash   bool   // true if a server-side hash is available
      HashAlgorithm string // "sha256" | "md5" | "dropbox-content-hash" | ""
      // Size is always available; not listed.
  }
  ```

- **Checksum comparison resolves a *comparable* hash, in this order, per pair:**
  1. If both sides expose the **same** server-side algorithm (both local → SHA-256; both
     Drive → MD5; etc.) → compare those hashes directly. Cheap, no transfer.
  2. Otherwise → the engine **reads the content and computes SHA-256 on both sides** to get a
     comparable result. For a cloud side this means a download. This is the *accepted cost of
     certainty*, since the user explicitly chose checksum mode for it.
  - Short-circuit: if sizes already differ, the files differ — no hashing needed either way.
- **Size / modified-date strategies use capability negotiation and never download.** At
  catalog-save time, validate the chosen strategy against both endpoints and reject/warn on
  unsupported combinations (e.g. modified-date with an S3 endpoint).
- **UI surfaces the cost.** When checksum mode on a given pair will require download-to-hash,
  the catalog editor and the preview show a clear "this comparison reads file contents from
  <cloud> and may be slow / incur transfer" notice — expected, not silent.

**Affects:** `features.md` §2 & §6 (define checksum as certainty-first + download fallback;
note the size/date capability limits), `architecture.md` (`StoragePort` capability descriptor).

---

### C4. Credential lifecycle & secrets storage ✅

**Problem.** `CLAUDE.md` mandates required config validated at **startup**, but cloud
credentials are entered **per destination in the catalog UI** — they don't exist at process
start, and differ per catalog. GDrive/Dropbox use **OAuth** (token refresh/expiry) with no
flow designed, and "env / keychain" never says where secrets actually live.

**Decision (Decided).** Secrets live in the **OS keychain / credential store** (macOS Keychain,
Windows Credential Manager, Linux Secret Service / libsecret). Secrets never sit in `app.db`.

**Solution.**

- `app.db` stores only a **non-secret reference** (e.g. `credential_ref` on the cloud
  endpoint); the actual key/token is fetched from the OS store by that reference.
- Reconcile "fail fast": validation happens at **catalog-save** and **pre-sync**, not at
  process startup. The composition root still validates app-global required config (DB path)
  at startup; per-catalog credentials are validated when the catalog is saved and again
  immediately before a sync (fail fast, just at the right boundary).
- OAuth (GDrive, Dropbox): document the authorization-code flow, where the refresh token is
  stored (keychain), and automatic refresh-on-expiry with explicit re-auth prompts on failure.
- Introduce a `SecretStore` port so the keychain is injected (testable with a fake), keeping
  business logic environment-agnostic per DI rules.

**Affects:** `architecture.md` (new `SecretStore` port; "Deployment Model" creds box),
`features.md` §6, new short "Secrets & Auth" section.

---

### C5. Deletion safety: first sync and out-of-scope files ✅

**Problem.** One-way mode "propagates deletes," but two dangerous cases are unspecified:
(a) **first sync to a populated destination** — with no prior `file_state`, a naive mirror
deletes every destination file not in the source; (b) **excluded files** — a `**/*.tmp`
exclude must not cause `foo.tmp` on the destination to be treated as "extra → delete."

**Recommended solution.**

- **Deletes require prior recorded state.** A file is deleted on the destination only if a
  `file_state` record shows it existed at the last sync and is now absent from the
  authoritative side. On a first sync (no state), extra destination files are **reported as
  "destination-only"** in the preview and **left untouched by default** — not deleted.
- **Filters scope deletes too.** Any file matching a global or catalog exclude (or failing an
  active include set) is out of scope for **all** operations — never copied, compared, **or
  deleted**. Out-of-scope destination files are invisible to the delete logic.
- The preview clearly distinguishes "will delete (was synced before, now gone from source)"
  from "exists only on destination (not in scope / never synced)".

**Deletion safety threshold (Decided).** When a run would delete more than a configurable
percentage of the destination's in-scope files (recommend default **25%**), the preview
requires an **explicit extra confirmation** before the sync can proceed — cheap insurance
against a misconfigured mirror wiping a destination. The threshold is a Settings value; the
confirmation states the count and percentage (e.g. "This will delete 4,120 of 5,300
destination files (78%). Confirm?").

**Affects:** `features.md` §3 & §4 (delete + filter scoping), `data-model.md` (state-driven
delete rule note).

---

## Significant — resolve before Phase 2 (Sync Engine)

### S1. "Streaming" claim contradicts the in-memory preview object 🔵

**Problem.** §10 promises the engine won't load all metadata into memory, but the sequence
diagram builds a full `PreviewResult` (all 12,450 diffs + byte totals), ships it over the Wails
bridge, and passes it **back** into `ExecuteSync` — holding the whole diff set in memory twice.

**Recommended solution.** Persist the preview to a **staging table** in `app.db`
(`preview_item`, keyed by a `preview_id`), computed during `RunPreview`. The UI queries it with
**pagination** for virtual scrolling; `ExecuteSync(ctx, previewId)` streams items from the table
rather than receiving a giant object. This satisfies the streaming guarantee, fixes the
preview→execute handoff, and naturally supports re-validation (see S2).

**Affects:** `data-model.md` (staging table), `architecture.md` (sync flow signatures),
`features.md` §10.

---

### S2. Preview → execute staleness (TOCTOU) 🔵

**Problem.** Execution acts on a diff computed earlier; files may change in between. Worst case
is checksum mode copying stale bytes or skipping a now-changed file.

**Recommended solution.** At execute time, **re-stat each file just before acting** (cheap:
size + mtime) and skip/re-evaluate if it changed since preview. Full re-hash is not required for
metadata strategies; for checksum mode, re-hash only if size/mtime changed. Record a
`revalidated`/`skipped_changed` detail in the log when the on-disk state no longer matches the
preview.

**Affects:** `features.md` §7, `architecture.md` (execute step note).

---

### S3. Two-way "newer wins" has no clock policy 🔵

**Problem.** "Newer file wins" assumes comparable mtimes across machines, filesystems
(FAT = 2-second granularity), timezones, and cloud upload-times. Clock skew silently corrupts
"newer."

**Recommended solution.**

- Compare mtimes in **UTC** with a **tolerance window** (recommend 2 seconds, to cover FAT
  granularity).
- If the two sides are within tolerance, treat as **equal** (no change), not a race.
- If mtimes are unreliable for an endpoint (e.g. S3 upload-time), fall back to the negotiated
  hash (C3) for that pair, and document that "newer wins" is unavailable there.
- When both sides changed and times are within tolerance → flag as **conflict**, don't guess.

**Affects:** `features.md` §3, conflict-detection section.

---

### S4. Comparison strategy ↔ conflict detection coupling 🔵

**Problem.** Conflict = "both sides changed since last sync," but the only stored content
signal is the optional `checksum`. Under **size**, a same-size edit is invisible (missed
conflict); under **modified_date**, a `touch` is a false change. The plan never says what
`file_state` captures per strategy, or acknowledges these limits.

**Recommended solution.**

- `file_state` always stores `size_bytes` and `last_modified`; it stores `checksum` **only when
  the catalog's strategy is checksum** (or when a server hash is freely available).
- "Changed since last sync" is evaluated using the **same signal as the catalog's comparison
  strategy** — consistency between compare and conflict logic.
- Document the known trade-offs explicitly in `features.md` §2: size = fastest, can miss
  same-size edits; modified_date = can false-positive on touch; checksum = accurate, costly.

**Affects:** `features.md` §2 & §10(conflict), `data-model.md` (`file_state` field notes).

---

### S5. Atomicity beyond graceful stop 🔵

**Problem.** Graceful stop avoids mid-copy corruption, but a crash/power loss mid-copy isn't
addressed; nor are dangling cloud multipart uploads.

**Recommended solution.** Establish a **write-to-temp + fsync + atomic rename** invariant for
local/external/network targets (write `name.ext.fs-tmp`, fsync, rename over the target). For
cloud, use the SDK's multipart/atomic-commit semantics and **abort incomplete uploads** on
failure or stop. Never leave a partially written file at the destination's final path.

**Affects:** `features.md` §11 (extend), `architecture.md` (adapter contract note).

---

### S6. Glob matching: library, exclude taxonomy, traversal pruning, cross-OS case ✅

**Problem.** Go's stdlib `path/filepath.Match` does **not** support `**`, which the entire
filter spec depends on. Also unspecified: the **kinds** of exclude users need, whether filters
**prune directory traversal** (a big perf win at scale), and whose **case-sensitivity** rule
applies when source and destination are on different OSes.

#### S6a. Exclude taxonomy and traversal pruning (Decided)

Users need three authoring categories of exclude. They collapse into **two execution
behaviors** — *prune* (never descend into a directory subtree) and *per-entry match* (test
each entry, skip matches) — which is what keeps filtering fast at scale.

| Authoring type        | Example                       | Anchoring         | `kind`          | Prunable?         | Engine behavior                                                            |
| --------------------- | ----------------------------- | ----------------- | --------------- | ----------------- | -------------------------------------------------------------------------- |
| Directory, anywhere   | `**/node_modules`             | floating (any depth) | `dir_anywhere`  | **Yes**           | On each *directory* entry, if its name ∈ dir-name set → `SkipDir`          |
| File type, anywhere   | `**/*.tmp`, `**/*.log`        | floating          | `glob`          | No                | On each *file* entry, test compiled globs; match → skip the file           |
| One-off file/dir      | `/temp/*`, `/project/src/note.txt` | anchored (from root) | `anchored_path` | Dir: **yes** / File: no | Exact relative-path lookup in a set; dir → `SkipDir`, file → skip          |

**Key properties:**

- **Anchoring is encoded in syntax, not a column.** A leading `/` anchors to the sync root
  (`/temp` ≠ `a/temp`); a `**/` prefix matches at any depth. Mirrors `.gitignore`.
- **Directory excludes are always safe to prune — even when include filters are present.**
  The spec already evaluates excludes before includes and a file matching an exclude is skipped
  regardless, so an excluded subtree can never contain an in-scope file. (Pruning is driven
  only by directory *excludes*, never by include logic.)
- **Only `glob` rules cost anything per file**, and that cost is a glob match on the lazy
  `DirEntry.Name()` — no stat, no open, no hash. Excluded files are dropped before any
  expensive operation.

**Solution — data model.** Add a `kind` column to **both** `filter_rule` and
`global_exclude_rule`: `dir_anywhere` | `glob` | `anchored_path`. (Explicit, not inferred —
`**/node_modules` as a directory vs. a file named `node_modules` is genuinely ambiguous, and
inference would violate the predictable/no-magic principle.)

**Solution — engine.** At sync start the `FilterEngine` builds, from the active rules
(global + catalog):

- a **set** of `dir_anywhere` directory names (O(1) lookup per directory),
- a **set** of `anchored_path` relative paths (O(1) lookup per entry),
- a compiled list of `glob` patterns (matched per file).

The traversal uses `filepath.WalkDir` (Go 1.16+) for the `LocalAdapter`; pruning is
`return filepath.SkipDir`. The `StoragePort` walk accepts a `ShouldDescend(relDir string) bool`
predicate built from the two prunable sets, so pruning logic lives in the core
`FilterEngine` while each adapter *executes* the skip in the way natural to it (local:
`SkipDir`; cloud: don't list the prefix). Entries stream (no full in-memory listing), honoring
§10.

**Solution — UI.** Create/Edit Catalog and Global Excludes offer the three categories directly
("Exclude a folder" → `dir_anywhere`, "Exclude by file pattern" → `glob`, "Exclude a specific
file or path" → `anchored_path`), each writing the matching `kind`.

**Library.** Adopt a maintained doublestar glob library (e.g. `bmatcuk/doublestar`) for `**`
support — pin as a Phase 2 build decision. Validate patterns at catalog-save time (§4).

#### S6b. Cross-OS case sensitivity (Decided)

Add a `case_sensitivity` field to `catalog` with values `sensitive` | `insensitive`. It governs
**both** glob/exclude matching **and** source↔destination path identity (whether `Foo.txt` and
`foo.txt` are the same file). Default to **`sensitive`** — it treats paths exactly as written,
which is predictable and matches case-sensitive sources (Linux, most cloud object stores).
Users syncing to a case-insensitive destination (Windows, macOS-default) set this to
`insensitive` to avoid `Foo.txt`/`foo.txt` collisions. Per-catalog (not global) is the right
granularity since a single user can have one catalog targeting a case-sensitive Linux share and
another targeting a case-insensitive external drive. The matcher (doublestar) and the
`dir_anywhere`/`anchored_path` set lookups are invoked in the mode the catalog specifies
(case-folded keys when `insensitive`).

**Affects:** `data-model.md` (`filter_rule.kind`, `global_exclude_rule.kind`,
`catalog.case_sensitivity` columns), `features.md` §4 & §5 (exclude taxonomy, anchoring rules,
case behavior), `ui-design.md` (Create/Edit Catalog + Global Excludes gain the type selector
and case option), `architecture.md` (`StoragePort.Walk` with `ShouldDescend` predicate;
FilterEngine builds sets + compiled globs; CompareEngine honors case setting).

---

### S7. Filesystem object coverage (dirs, symlinks, permissions, normalization) ✅

**Problem.** The plan only ever says "files." Undefined: empty directories, directory
create/remove on destination, symlinks, permission/mode bits, and macOS NFC/NFD filename
normalization (a notorious cross-platform sync bug).

**Decision (Decided) — v1 scope, with deferrals documented as future enhancements.**

- **Directories:** create destination directories as needed; **do not** sync empty directories
  by default (document this); remove a destination directory only when it becomes empty after
  in-scope deletes.
- **Symlinks:** **skip in v1** (log as skipped), do not follow — following risks cycles and
  escaping the sync root. → **Future enhancement:** configurable symlink handling
  (skip / follow / copy-as-link).
- **Permissions/mode:** out of scope for v1; copy content + mtime only. → **Future
  enhancement:** preserve permission/mode bits (and ownership where applicable).
- **Unicode normalization:** normalize `relative_path` to **NFC** for matching/state keys so
  macOS (NFD) and other platforms reconcile. Document the rule.

**Affects:** new `features.md` section "Filesystem Object Handling"; the symlink and
permission deferrals go in `features.md` "Future Features".

---

### S8. Concurrency & app interaction model ✅ / 🔵

**Problem.** Is execution sequential or parallel? Can two catalogs run at once? Can the user
edit a catalog or run a preview while a sync is running (SQLite write-locking)?

**Decision (Decided).** Execution is **sequential in v1** — one file at a time — keeping the
"check `ctx.Done()` between files" stop model and error accounting simple.

**Recommended (confirm) for the rest:**

- **One active sync at a time** application-wide in v1. Starting a sync while one is running is
  disallowed (button disabled), avoiding SQLite write contention and state races.
- Catalog **edits are blocked** for a catalog while it is syncing; previews of *other* catalogs
  are allowed (read-only).
- Use SQLite in **WAL mode** with a single writer to keep reads (log viewing) responsive during
  writes.

**Affects:** `architecture.md` (execution + concurrency note), `features.md` §9.

---

## Minor — resolve before the relevant phase

### M1. Migration mechanism & database location ✅

**Decision.**

- Add a `schema_migrations` table (integer version). Migrations are **forward-only, numbered**,
  applied at startup before the app serves any request. No silent auto-fixups; a migration
  failure is fatal (fail fast).
- `app.db` lives in the per-OS application data directory (macOS:
  `~/Library/Application Support/file-synchronizer/`; Windows: `%APPDATA%\file-synchronizer\`;
  Linux: `$XDG_DATA_HOME/file-synchronizer/` or `~/.local/share/file-synchronizer/`). The
  resolved path is **injected at the composition root** — tests pass a temp path, not an env
  branch.

**Affects:** `data-model.md` (`schema_migrations`), `architecture.md` (composition root,
db-path injection).

### M2. Operational logging vs. sync activity logging ✅

**Decision.** `LogPort` is the **sync activity** log (per-file actions, persisted to SQLite).
App-level diagnostics (crashes, adapter errors, startup) go to a **separate operational
logger** writing to a rotating file in the app-data dir, default level `info`. The two concerns
stay distinct — the operational logger is not a port the core depends on for business logic.

**Affects:** `architecture.md` (logging section distinguishing the two).

### M3. Sync log retention ✅

**Decision.** Retain the **last N sync runs per catalog**, default **N = 50**, adjustable in
Settings. Pruning runs on app start (delete runs beyond the limit for each catalog, cascading
to their `sync_log_entry` rows). Bounded, predictable storage; no time-based component in v1.

**Affects:** `features.md` (Settings — retention), `data-model.md` (retention note),
`ui-design.md` (Settings screen gains the retention value).

### M4. Cloud path identity & listing consistency ✅

**Decision.** Cloud targets are selected via a **built-in folder picker**: after the user
supplies credentials / completes OAuth, they browse the provider in-app and pick a folder; we
store the provider's **stable identifier** (Google Drive folder ID, S3 bucket+prefix, Dropbox
path) in `sync_pair.destination_path`/`source_path`, not a display path. The adapter maps that
identifier ↔ `relative_path` internally. Note S3 listing is **eventually consistent** — the
engine must not assume read-after-write for listings (re-list rather than cache aggressively).

**Affects:** `features.md` §6 (folder picker + stored identifier), `architecture.md`
(adapter maps identifier ↔ relative path; S3 consistency note), `ui-design.md` (cloud picker in
Create/Edit Catalog).

### M5. Single-instance enforcement ✅

**Decision.** Acquire a **single-instance lock** at startup (lockfile or OS primitive). A second
launch does not open a new window or touch `app.db`; it **focuses the existing window** and
exits. Prevents SQLite lock contention and state races.

**Affects:** `architecture.md` (startup / composition root).

---

## Post-Review Revisions

Decisions made after the original review, recorded as follow-up entries (the items above are
left as-decided; this section captures what changed and why).

### R1. Filters move from catalog level to sync-pair level ✅

**Context.** The original model (and C1) placed `filter_rule` at the **catalog** level — one
filter set shared by every pair in a catalog. During data-model review it became clear this
can't express a common real case: a single catalog with one pair backing up photos (include
`**/*.jpg`, exclude `**/*.raw`) and another backing up source code (exclude `node_modules`,
`**/*.tmp`). A shared catalog-level filter set would wrongly apply both.

**Decision.** `filter_rule.catalog_id` becomes `filter_rule.sync_pair_id` — **filters are
scoped per sync pair.** Each pair carries its own include/exclude set. This also aligns filters
with `file_state` and `preview_item`, which C1/S1 already key at the pair level.

- `global_exclude_rule` is **unchanged** — it stays application-wide and is evaluated before
  each pair's own filters (the same three-`kind` taxonomy from S6 applies to it).
- `case_sensitivity` and `comparison_strategy`/`sync_mode` remain **catalog-level** — only
  filters moved. (Per-pair comparison strategy was considered and deferred as YAGNI; revisit if
  a concrete need appears.)
- Evaluation order per pair: global excludes → pair excludes → pair includes.

**Affects:** `data-model.md` (`filter_rule.sync_pair_id`; ERD `SYNC_PAIR ||--o{ FILTER_RULE`),
`features.md` §1 & §4 & §5 (filters are per-pair; globals apply to every pair),
`architecture.md` (FilterEngine builds predicates once per pair from global + pair rules),
`ui-design.md` (Create/Edit Catalog filter editor nested under each pair; Catalog Detail shows
filters per pair), `phases.md` (per-pair filter editor + engine wiring).

### R2. Comparison strategy moves from catalog level to sync-pair level ✅

**Context.** R1 left `comparison_strategy` at the catalog level and explicitly deferred a
per-pair strategy as YAGNI. A subsequent review found the same justification that drove R1
applies here: a single catalog can hold a photo-backup pair (best compared by `modified_date`)
and a source-code pair (best compared by `checksum`). One catalog-wide strategy can't serve
both. **This supersedes the "comparison strategy remains catalog-level" note in R1.**

**Decision.** Move `comparison_strategy` from `catalog` to `sync_pair`. Each pair selects its
own `size` | `modified_date` | `checksum`. A catalog with multiple pairs may mix strategies.

- `sync_mode` and `case_sensitivity` **remain catalog-level** — only comparison strategy moved.
  (No stated need to vary sync mode per pair; left as-is per YAGNI.)
- The C3 capability negotiation and S4 conflict-signal consistency are now evaluated **per
  pair** against that pair's own endpoints (e.g. `modified_date` is rejected for a pair whose
  endpoint is S3, without affecting other pairs in the catalog).
- Note the distinction surfaced during discussion: a **filter** decides whether a file is in
  scope; a **comparison strategy** decides how an in-scope file is judged changed. They are
  separate axes — both now live at the pair level, but they are not the same setting.

**Affects:** `data-model.md` (`comparison_strategy` moves CATALOG → SYNC_PAIR),
`features.md` §1 & §2 & §12 (strategy is per-pair; conflict signal follows the pair),
`architecture.md` (`NegotiateStrategy` uses `pair.comparison_strategy`; per-pair save-time
validation), `ui-design.md` (Comparison selector inside each pair; Catalog Detail + Preview
show it per pair), `phases.md` (per-pair strategy selector + schema/validation wiring).

### R3. Unify `global_exclude_rule` and `filter_rule` into one table ✅

**Context.** The model had two tables — `filter_rule` (pair-scoped, include/exclude) and
`global_exclude_rule` (app-wide, exclude-only) — with overlapping columns. From the user's
perspective they are the **same concept**: a pattern + a `kind` that decides scope membership.
They already shared the `kind` taxonomy and the same editor UI; the only real difference is
*scope*.

**Decision.** Treat scope as an **attribute, not a type**, and merge into a single `filter_rule`
table. Scope is expressed by a **nullable `sync_pair_id`**: set → pair-scoped; `NULL` → global
(applies to every pair of every catalog). `description` and `enabled` are promoted to all rules
(toggle/label any rule, not just global ones). The seeded OS-artifact defaults become global
rows (`sync_pair_id = NULL`).

- A CHECK constraint enforces `sync_pair_id IS NULL ⇒ mode = 'exclude'` — there is no "global
  include."
- The `FilterEngine` loads a pair's effective rules in one query (global rows + that pair's
  rows) instead of unioning two table shapes.

**Trade-off accepted.** A nullable FK plus a mode CHECK is a slightly looser schema than two
tight tables, but it expresses the concept the way users actually think about it (one kind of
rule, scoped globally or to a pair) and removes duplicated structure. Global excludes remain a
distinct *UX feature* (Settings screen, seeding) — just not a distinct *entity*.

**Affects:** `data-model.md` (drop `GLOBAL_EXCLUDE_RULE`; `filter_rule` gains nullable
`sync_pair_id` + `description` + `enabled` + mode CHECK), `features.md` §4 & §5 (globals are
filter rules with global scope), `architecture.md` (FilterEngine single-query load),
`ui-design.md` (Settings reframed as global-scope rules), `phases.md` (one table + seeding).

### R4. Combine size and date into a single `size_and_date` strategy ✅

**Context.** The comparison strategies were `size` | `modified_date` | `checksum` (three
independent options). In practice a metadata comparison wants **both** signals together: if the
size or the timestamp differs, the file should be copied.

**Decision.** Collapse the metadata strategies into one: the enum becomes
**`size_and_date` | `checksum`** (two options). `size_and_date` flags a file as different when
**either** size **or** last-modified differs, and is the **default**. Stand-alone size-only and
date-only strategies are removed (YAGNI — no stated need).

- The two-way clock policy (UTC mtime, 2-second tolerance, from S3-the-decision) applies to the
  date half of `size_and_date`.
- **S3 interaction (supersedes C3's "reject modified_date on S3"):** S3's `LastModified` is
  upload time, so the date half is unreliable. Rather than silently dropping it, the catalog
  editor surfaces this **explicitly at save time** for a `size_and_date` pair on S3 — the pair
  compares by **size only**, or the user switches it to `checksum`. No silent fallback.

**Affects:** `data-model.md` (`comparison_strategy` enum), `features.md` §2 & §6 & §12
(strategy table, S3 handling, conflict signal), `architecture.md` (`NegotiateStrategy`),
`ui-design.md` (Comparison selector shows `Size & Date` / `Checksum`), `phases.md`
(`CompareEngine` two strategies + S3 save-time handling).

### R5. Include filters — considered for removal, kept ✅

**Context.** During UI design we questioned whether include filters earn their keep, and briefly
planned to drop them (which would also have removed `filter_rule.mode` and the R3 mode CHECK).

**Decision.** **Keep includes.** The deciding case is allowlisting — "sync *only* `**/*.jpg`
from a mixed folder" — which excludes cannot express (glob has no negation). Includes stay a
**pair-level, opt-in** capability with these semantics (already in the committed schema, so no
change was needed):

- An **empty include set means "include everything"** — there is no literal `**/*` default row
  (such a row would be a no-op that paradoxically blocks allowlist behavior until deleted).
- When ≥1 include exists, only files matching an include are in scope; **excludes always win.**
- **Global rules remain exclude-only** (R3 CHECK preserved) — a global allowlist is nonsensical.

**Affects:** none structurally (schema already supported it). `ui-design.md` Edit Pair modal
re-adds the Includes sub-list after the rewrite had removed it.

### R6. Scan is an interactive, editable reconciliation ✅

**Context.** The original preview was a passive confirm/cancel list. UI design established that
the user should be able to **override the action on any file** before syncing — change copy
direction, switch to delete, or ignore — and that this same control should resolve conflicts.

**Decision.** The scan result is editable. Each file has a `proposed_action` (engine-computed)
and a `chosen_action` (user-overridable; what executes). Per-file actions: `copy_to_dest`,
`copy_to_source`, `delete`, `ignore`. The `sync_mode` only generates defaults (R2/R1 lineage);
overrides may deviate and are flagged. Multi-select bulk apply is supported. `Ignore` is
this-run-only.

- **Conflict resolution collapses into this control** — no separate conflict dialog. A conflict
  row proposes `decide`; the user picks `→Dest` / `←Source` / `Ignore`. `Sync` is blocked until
  all conflicts are resolved or ignored.
- **Schema ripples:** `preview_item` gains `proposed_action` + `chosen_action` (replacing the
  old `direction`); `sync_log` gains `files_ignored` (replacing `files_skipped`);
  `sync_log_entry.action` collapses the `conflict_*` values into ordinary actions plus `ignored`
  (`copy_to_dest`/`copy_to_source`/`delete_dest`/`delete_source`/`ignored`/`error`) and gains a
  `was_conflict` flag so history still shows which rows were conflicts.

**Affects:** `data-model.md` (`preview_item`, `sync_log`, `sync_log_entry`), `features.md` §7
(interactive scan), §8 (scan filters), §9 (ignored stat), §12 (inline conflict resolution),
`ui-design.md` (already reflects this — Scan Results screen).

### R7. Frontend stack: Svelte on Wails v2 ✅

**Context.** The frontend library was left open. The deciding requirement is the **Scan Results
screen**: a virtualized, *editable* list of 10k+ rows (per-row action control, multi-select,
bulk apply, filter tabs, conflict-blocking) plus high-frequency live progress updates. The
goal is "simple and easy to maintain," with dark/light mode.

**Decision.** Build the frontend with **Svelte + Vite** inside **Wails v2**.

- Svelte compiles to small vanilla JS (no virtual-DOM runtime) — fast and tiny in a webview;
  components are low-ceremony and readable, the best fit for "simple/maintainable."
- **TanStack Virtual** (Svelte adapter) handles the virtualized scan list and log viewer — a
  proven tool for the one genuinely hard widget; row/selection state stays in Svelte.
- **Theming:** CSS custom properties + `prefers-color-scheme`, persisted. No CSS-in-JS.
- **State:** Svelte's built-in reactivity/stores; **no** Redux/Pinia-style library (YAGNI).
- **Thin view layer:** all logic stays in the Go core behind ports; the UI calls Wails-bound
  methods (`RunScan`, `ExecuteSync`, `StopSync`, `SaveCatalog`, …) and renders Go events. This
  keeps the framework choice low-stakes — a thin event-driven view is cheap to re-skin.
- **Wails v2 (stable)**, not v3-alpha (fail-fast / no speculative tech).

**Considered:** Vue 3 (strong, more mainstream — the swap-in if ubiquity is later preferred);
React (best off-the-shelf table tooling but heaviest/most boilerplate); vanilla/Lit (rejected —
hand-rolling a virtualized editable grid is the maintenance burden we want to avoid).

**Affects:** `architecture.md` (Technology Stack table + thin-view-layer note), `phases.md`
(Phase 4 scaffold tasks). Project `CLAUDE.md` file-structure note updated (`web/` is Svelte).

### R8. Rename "pair" → "mapping" (user-facing and schema) ✅

**Context.** "Pair" is engineer-speak; users don't think in pairs. "Set" (considered) is too
vague and doesn't convey source→destination. "Folder Pair" (the domain standard) keeps "pair"
and wrongly implies folders (our endpoints include S3 buckets, Drive locations). **Mapping** —
"map a source to a destination" — is endpoint-agnostic, conveys direction, and reads naturally.

**Decision.** Rename the concept to **mapping** **everywhere** — UI labels, schema entity, and
all plan docs — for one consistent vocabulary.

| Was | Now |
| --- | --- |
| `sync_pair` (table/entity) | `mapping` |
| `sync_pair_id` (FK) | `mapping_id` |
| "pair" / "sync pair" (prose, UI) | "mapping" |
| "Add/Edit/New Pair" (UI) | "Add/Edit/New Mapping" |

**Note for this record:** entries C1–R7 above were written before this rename and still say
`sync_pair` / `sync_pair_id` / "pair" — that is the historical name. Per this record's policy
(don't rewrite history; add a follow-up), they are left as-written; read `sync_pair` ≡
`mapping` and `sync_pair_id` ≡ `mapping_id` throughout the earlier entries.

**Affects:** `data-model.md`, `architecture.md`, `features.md`, `ui-design.md`, `phases.md`
(all renamed). `decisions.md` C1–R7 intentionally retain the old term as history.

### R9. Iconography — OS app icon + in-list status/action icons ✅

**Context.** A 10k+ row scan list is far easier to read with glanceable icons than with text
per row; and the app needs an OS icon (taskbar/dock/window/installer).

**Decision.**

- **OS app icon:** a single `build/appicon.png` (1024×1024) source; Wails generates the
  platform variants (`.icns` / embedded `.ico` / Linux PNG) at build time.
- **In-list icons:** every scan row carries a **status icon** (New `+`, Modified `±`,
  Deleted `🗑`, Conflict `⚠`, Unchanged `=`) and the ACTION control shows a **direction/action
  icon** (→ Dest, ← Source, Delete, Ignore `⊘`, Decide `?`). A ⚑ marks rows whose chosen action
  deviates from the `sync_mode` default.
- **Accessibility:** icon carries the meaning; color only reinforces — **never color alone**
  (colorblind- and theme-safe).
- **Icon set:** **Lucide** (`lucide-svelte`) — tree-shakeable inline SVGs, consistent, MIT;
  also used for top-bar/modal controls.

**Affects:** `architecture.md` (Technology Stack: in-app icons + OS app icon rows),
`ui-design.md` (Scan Results icon legend), `features.md` §10 (icon acceptance criterion),
`phases.md` (Phase 4: Lucide + app-icon tasks).

### R10. Scan filters, search, and "All (incl. unchanged)" visibility ✅

**Context.** With large scans the user needs to control what the list shows. The default should
be the actionable view, with the ability to also see *every* file examined.

**Decision.**

- **Default filter = Changes** (all pending actions). Categories: Changes /
  **All (incl. unchanged)** / New / Modified / Deleted / Conflicts / Ignored.
- **Path/filename search box** composes with the category filter.
- **The list shows only in-scope files.** Files removed by a global exclude, a mapping exclude,
  or a non-matching include allowlist are never enumerated, stored, or shown — not even under
  "All (incl. unchanged)". Excluded directories are pruned during the walk.
- **"All (incl. unchanged)" lists unchanged in-scope files.** `preview_item` persists **every
  in-scope file** (including `no_change`), not just actionable rows. This is **disk-backed and
  paginated / virtual-scrolled**, so memory stays bounded; the cost is scan-time insert volume
  and a larger *transient* preview table (pruned after the run) that scale with the **in-scope**
  file count — not total files on disk, since excluded subtrees are pruned. (Chosen over a lean
  "count only" approach so the "would this sync if it changed?" view always works.)

**Affects:** `data-model.md` (`preview_item` persists all scanned files; `no_change` rows),
`features.md` §8 (filter set + search) & §10 (scanned-file persistence note),
`ui-design.md` (Scan Results filters + search box), `phases.md` (Phase 4 filter/search tasks).

### R11. Testing strategy ✅

**Context.** Everything we build must be tested; we also have large-scale performance goals
(§10) that ordinary unit/integration tests don't cover.

**Decision.** Three test kinds — **unit** (core logic with injected fakes), **integration**
(real temp dirs for the engine, real SQLite, mocked cloud SDKs), **performance** (benchmarks +
large-fixture tests asserting bounded memory/throughput, build-tagged and run in a separate
job). CI runs `-race`. **Coverage: gate core packages (~80%), report the rest** — rigor where
the logic/risk lives, no low-value tests forced on glue. Testing is continuous (per phase), not
a phase. Full detail in [`testing.md`](testing.md).

**Affects:** new `testing.md`; `phases.md` (cross-cutting note + per-phase test tasks);
`CLAUDE.md` testing section (adds the performance type + pointer).

### R12. CI/CD and build pipeline ✅

**Context.** We need automated checks and reproducible cross-platform deliverables. Wails builds
the native webview per OS, so there is no single-host cross-compile of the packaged app.

**Decision.** GitHub Actions. A **continuous workflow** (lint + `vet` + `-race` tests +
core-coverage gate) on every PR; a **performance workflow** (scheduled/manual) for the perf
tests; a **release workflow** on tag `vX.Y.Z` that builds on `ubuntu`/`macos`/`windows` runners,
produces platform artifacts + a `SHA256SUMS`, and publishes a **GitHub Release**. No auto-update
in v1 (YAGNI). Full detail in [`ci-cd.md`](ci-cd.md).

**Affects:** new `ci-cd.md`; `phases.md` (Phase 1 CI setup; Phase 7 release workflow).

### R13. User documentation (in-app, embedded) ✅

**Context.** Users need docs; the app should work offline.

**Decision.** Author docs as **Markdown in the repo**, **embed in the binary** via Go
`//go:embed`, and render them in a **Help modal** reached from the workspace top bar; provide an
**export/download** option. Single source of truth, version-locked to the app, fully offline.
(Online publishing was considered and deferred — not needed for v1.)

**Affects:** `features.md` §14; `architecture.md` (Technology Stack: docs-embedding row);
`phases.md` (Phase 4 Help modal; Phase 7 content finalization).

### R14. Code signing — deferred, checksums first ✅

**Context.** Signed executables avoid OS "unidentified developer"/SmartScreen warnings, but
require procured certificates (Apple Developer ~$99/yr; Windows code-signing ~$200–400/yr).

**Decision.** **Ship initial releases unsigned with published `SHA256SUMS`**; document the OS
warnings and checksum verification. Add signing later in the Release & Distribution phase:
macOS Developer ID + notarization, Windows Authenticode (pursue EV), Linux GPG-signed checksums;
all credentials as encrypted CI secrets. Planned now so the pipeline leaves room for it.

**Affects:** `ci-cd.md` (signing section); `phases.md` (Phase 7 deferred signing tasks).

---

## Resolution Checklist

All decisions below have been reflected in the main plan docs (`[x]`).

- [x] C1 — `sync_pair_id` added to `file_state` + `sync_log_entry`; multi-pair flow documented
- [x] C2 — error model (status, action, `files_errored`) added
- [x] C3 — `StoragePort` compare-capability negotiation documented
- [x] C4 — `SecretStore` port + OS-keychain + OAuth flow documented
- [x] C5 — state-driven delete rule + filter-scopes-deletes documented
- [x] S1 — preview staging table + streaming execute documented
- [x] S2 — execute-time re-validation documented
- [x] S3 — mtime tolerance / clock policy documented
- [x] S4 — per-strategy state capture + trade-offs documented
- [x] S5 — atomic write (temp + rename) invariant documented
- [x] S6 — exclude `kind` taxonomy + `ShouldDescend` pruning + doublestar + `case_sensitivity` documented
- [x] S7 — filesystem object handling section added
- [x] S8 — single-sync / WAL / edit-locking model documented
- [x] M1 — migrations table + db location documented
- [x] M2 — operational logging separated from activity logging
- [x] M3 — log retention policy documented
- [x] M4 — cloud path identity + listing consistency documented
- [x] M5 — single-instance enforcement documented
- [x] R1 — `filter_rule` moved to `sync_pair_id`; filters scoped per pair across all docs
- [x] R2 — `comparison_strategy` moved from `catalog` to `sync_pair`; strategy scoped per pair across all docs
- [x] R3 — `global_exclude_rule` + `filter_rule` unified into one `filter_rule` table (nullable `sync_pair_id` = scope)
- [x] R4 — comparison strategies collapsed to `size_and_date` | `checksum`; explicit S3 date handling
- [x] R5 — include filters kept (allowlisting); empty = include-all, no default `**/*`; globals exclude-only
- [x] R6 — scan is interactive: `preview_item` proposed/chosen action, inline conflict resolution, `files_ignored`, `was_conflict`
- [x] R7 — frontend stack locked: Svelte + Vite + TanStack Virtual + CSS variables on Wails v2
- [x] R8 — renamed "pair" → "mapping" everywhere (UI + schema `mapping`/`mapping_id` + spec docs); decisions C1–R7 retain old term as history
- [x] R9 — iconography: OS app icon (`build/appicon.png`) + in-list status/action icons (Lucide, icon-not-color-alone)
- [x] R10 — scan filters (default Changes) + path search; `preview_item` persists all **in-scope** files (incl. unchanged) for "All (incl. unchanged)"; excluded files never stored/shown
- [x] R11 — testing strategy (unit/integration/performance; gate core ~80%) → `testing.md`
- [x] R12 — CI/CD (PR lint+test+coverage; tagged cross-platform release to GitHub Releases) → `ci-cd.md`
- [x] R13 — user docs embedded via `go:embed`, Help modal + export
- [x] R14 — code signing deferred (checksums first); planned per-platform in Phase 7
