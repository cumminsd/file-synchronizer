# CI/CD, Build & Release

Continuous integration and release automation run on **GitHub Actions**. Builds are
**cross-platform on native runners** because Wails compiles against each OS's native webview —
there is no single-host cross-compile of the packaged desktop app.

## Continuous workflow (every PR and push to `main`)

Fast feedback (target: a few minutes), so it excludes the long performance tests.

- **Lint:** `golangci-lint` + `go vet`.
- **Build sanity:** compile on `ubuntu-latest`.
- **Test:** `go test -race ./...` — unit + integration (perf tests skipped via `-short` / build
  tag).
- **Coverage:** generate a report; **fail the build if core packages fall below ~80%**
  (`internal/sync`, `internal/catalog` and their filter/conflict logic — see `testing.md`);
  adapters/main/UI are reported but not gated. Upload coverage as an artifact.

## Performance workflow (scheduled / manual)

Runs the `perf`-tagged tests and benchmarks (large fixtures) on a schedule (e.g. nightly) or on
demand. Kept out of PR CI to keep pull-request feedback fast.

## Release workflow (on tag `vX.Y.Z`)

- **Build matrix** on native runners — `ubuntu-latest`, `macos-latest`, `windows-latest` — each
  running `wails build` to produce its platform deliverable.
- **Artifacts:** macOS `.app`/`.dmg` (or zip), Windows `.exe`/installer, Linux binary / AppImage
  / tarball.
- **Checksums:** generate a `SHA256SUMS` file across all artifacts — the interim integrity
  guarantee until code signing is in place.
- **Publish:** create a **GitHub Release** for the tag with the artifacts + `SHA256SUMS`.
- **Versioning:** semver tags drive releases; the version and commit are embedded in the binary
  via `-ldflags`.

## Code signing (deferred — see Release & Distribution phase)

Initial releases ship **unsigned with published checksums**; signing is planned for later, once
certificates are procured. The plan, per platform:

- **macOS:** sign the `.app` with a **Developer ID Application** certificate, then **notarize**
  with `notarytool` and **staple** the ticket (avoids Gatekeeper blocking). Requires the Apple
  Developer Program (~$99/yr).
- **Windows:** **Authenticode**-sign the `.exe`/installer with `signtool`; an **EV** certificate
  earns SmartScreen reputation fastest. Requires a code-signing certificate (~$200–400/yr).
- **Linux:** binaries are typically unsigned; optionally **GPG-sign** the `SHA256SUMS` (and/or
  sign packages for distro repos).

Until then, document the "unidentified developer / SmartScreen" warnings users will see and how
to verify the published checksums.

## Secrets & runners

- **GitHub-hosted runners** (ubuntu/macos/windows); self-hosted is not needed.
- All credentials — signing certs, notarization keys, tokens — are stored as **encrypted GitHub
  Actions secrets**, never committed to the repo (consistent with the secrets-management rules in
  `architecture.md`).
