# Testing Strategy

All code ships with tests. A change is not "done" until it has tests. Every test is one of three
kinds — **unit**, **integration**, or **performance** — and follows the project's
dependency-injection rules: fakes/stubs are injected at test composition, and there are **no
environment branches** (`os.Getenv("ENV") == "test"`, etc.) in business logic.

## Test types

| Type | Scope | Real resources? | Runs in PR CI |
| --- | --- | --- | --- |
| Unit | Core business logic in isolation | None — all ports faked | Yes (fast) |
| Integration | A component with its real collaborators | Temp dirs, real SQLite, mocked cloud SDKs | Yes |
| Performance | Large-scale goals (§10) | Generated large fixtures | No — separate/scheduled job |

### Unit

Pure logic in the core (`SyncEngine`, `CompareEngine`, `FilterEngine`, `ConflictDetector`,
`CatalogManager`) with **injected fakes** for every port (`StoragePort`, `StatePort`, `LogPort`,
`SecretStore`, `Clock`). Fast, deterministic, no real filesystem/network/DB.

Examples: glob/`kind` matching and pruning predicates; comparison strategies
(`size_and_date`, `checksum`) including the equal-within-tolerance rule; conflict detection given
a fake `file_state`; state-driven delete eligibility; `proposed_action` generation per sync mode.

### Integration

Exercise real collaborators:

- `SyncEngine` end-to-end against **real temporary directories** via `LocalAdapter` — never mock
  the filesystem.
- SQLite adapters against a real SQLite database (file or `:memory:`), with migrations applied.
- Cloud adapters against **mocked SDK clients** (no live cloud) — verify request/response
  mapping, capability negotiation, and error handling.

Examples: create catalog → scan temp dirs → execute → assert files copied/deleted and
`file_state`/`sync_log` persisted; graceful stop mid-run leaves no partial file; atomic
temp-then-rename; deletion-safety threshold; first-sync "destination-only" left untouched;
`preview_item` proposed vs chosen action drives execution.

### Performance

Validate the §10 large-scale goals: **memory does not grow proportionally with file count**;
scan/sync handle 10k–100k+ in-scope files; the preview is disk-backed and paginated.

- Go **benchmarks** (`testing.B`) for hot paths: walk+filter, compare, hashing, preview
  pagination.
- **Large-fixture tests**: generate an N-file temp tree, run a scan/sync, and assert bounded
  memory (`runtime.MemStats`) and acceptable throughput.
- Gated behind a build tag (`//go:build perf`) or skipped under `-short`, so they do **not** run
  in PR CI — they run in a dedicated scheduled/manual job (see `ci-cd.md`).

## Coverage policy

- CI **gates core packages** — `internal/sync`, `internal/catalog` (and the filter/conflict
  logic within) — at **~80%**; the build fails below the threshold.
- Adapters, the composition root/`main`, and UI glue: coverage is **reported** as an artifact
  but **not** hard-gated.
- Rationale: enforce rigor where the logic and risk live; avoid forcing low-value tests on glue
  and boilerplate.

## Conventions

- Standard library `testing`; table-driven tests; **`-race` always** in CI.
- Keep dependencies minimal; a light assertion/mocking helper is acceptable but not required.
- Test files live beside the code (`_test.go`). Integration and performance tests that need real
  resources or are slow are **build-tagged** so the default `go test ./...` stays fast.
- Fakes are defined per-package or in a shared testing helper and **injected** in test setup —
  consistent with the composition-root/DI design. No test-only branches in production code.
- **Frontend (Svelte):** because all business logic lives in Go, UI testing is intentionally
  light — a thin end-to-end smoke test (create catalog → scan → sync → summary) validates the
  Wails wiring rather than a heavy JS unit suite (YAGNI).

## Per-phase expectation

Testing is **continuous**, not a phase. Each implementation phase ships with the tests for its
own scope (see `phases.md`): Phase 1 catalog/state with in-memory SQLite; Phase 2 compare engine
units + sync engine integration on temp dirs + first performance fixtures; Phase 3 conflict
scenarios; Phase 4 a UI smoke E2E; Phase 6 cloud adapters with mocked SDKs.
