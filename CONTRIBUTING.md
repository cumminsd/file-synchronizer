# Contributing to File Synchronizer

Thank you for your interest in contributing! Before opening a pull request, please review our engineering standards and workflow below.

## Core Engineering Principles

1. **Test-Driven Development (TDD) First:**
   - Write tests **before** implementation.
   - Core engine changes (`SyncEngine`, `FilterMatcher`, conflict resolution) must include thorough unit and integration tests using temp directories or injected fakes.
   - Cloud storage adapters must be tested against mocked SDK clients.
2. **Ports & Adapters (Dependency Injection):**
   - Core business logic must remain environment-agnostic and depend only on port interfaces (`StoragePort`, `StatePort`, `LogPort`, `SecretStore`).
   - All adapters are injected at the composition root (`main.go`). Never add `if env == "test"` branches in core code.
3. **Fail Fast:**
   - Validate required configuration at startup; never silently fall back or degrade.

## Pull Request Workflow

1. Fork the repository and create a feature branch from `main`.
2. Ensure all tests pass locally via `task test` (`task test:backend` and `task test:ui`) and `go vet ./...`.
3. Keep PRs focused and well-scoped; include tests demonstrating the fix or new behavior.
4. Use [Conventional Commits](https://www.conventionalcommits.org/) for commit messages (e.g., `feat(engine): ...`, `fix(ui): ...`, `test(sqlite): ...`).

## Versioning & Releases

- `VERSION` holds only the bare semantic version (`X.Y.Z`).
- Do not manually bump `VERSION` or create release tags in PRs; releases are automated via `.github/workflows/release.yml`.
