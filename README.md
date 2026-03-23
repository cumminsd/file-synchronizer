# File Synchronizer

A cross-platform desktop application for keeping files organized and up-to-date across multiple locations — local folders, external drives, network drives, and cloud storage services.

## Features

- **Catalogs** — Named sync jobs grouping one or more source/destination pairs with rules
- **Sync Modes** — One-way (either direction) or two-way synchronization, including deletes
- **Comparison Strategies** — Compare files by size, last-modified date, or SHA-256 checksum
- **Include / Exclude Filters** — Scope syncs by file extension, folder name, or specific filename
- **Pre-Sync Review** — See every file that will change before committing to any action
- **Conflict Detection** — Identifies files modified on both sides since the last sync (two-way mode)
- **Activity Logs** — Full timestamped log of every sync action, stored locally in SQLite

## Supported Destinations

| Type           | Examples                          |
| -------------- | --------------------------------- |
| Local folder   | Any filesystem path               |
| External drive | Mounted USB / external disk       |
| Network drive  | UNC path or mounted network share |
| AWS S3         | S3 bucket + prefix                |
| Google Drive   | Drive folder                      |
| Dropbox        | Dropbox folder                    |

## Technology

| Component     | Technology                             |
| ------------- | -------------------------------------- |
| Backend       | [Go](https://go.dev/)                  |
| Desktop shell | [Wails](https://wails.io/)             |
| Database      | [SQLite](https://www.sqlite.org/)      |
| Cloud SDKs    | AWS SDK, Google Drive API, Dropbox SDK |

## Project Plan

See the [`plan/`](plan/) folder for architecture diagrams, feature specifications, data model, UI design, and implementation phases.

## Status

This project is in the planning phase. See [`plan/phases.md`](plan/phases.md) for the implementation roadmap.

## License

See [LICENSE](LICENSE).
