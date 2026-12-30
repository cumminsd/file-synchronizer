# Security Policy

## Reporting a Vulnerability

We take security issues in File Synchronizer seriously, including credential handling, path traversal, storage adapter isolation, and auto-update verification.

If you discover a security vulnerability, **please do not open a public GitHub issue**. Instead, report it privately using **GitHub Security Advisories** ("Report a vulnerability" under the **Security** tab of this repository).

Please include:
- A description of the vulnerability and potential impact.
- Steps to reproduce or a proof of concept.
- Affected version(s), storage backend(s), and platform(s).

We will acknowledge receipt and work with you on a fix before public disclosure.

## Credential & Data Guidance

- Cloud storage credentials are stored via the OS keyring (`KeyringStore`), never in plain-text configuration files.
- Release binaries and installers are verified via `SHA256SUMS.txt` checksums during auto-updates.
