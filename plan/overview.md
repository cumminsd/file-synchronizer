# Project Overview

## Goal

File Synchronizer is a cross-platform desktop application that helps users keep files organized and up-to-date across multiple locations — local folders, external drives, network drives, and cloud storage services.

## Problem Statement

Users work across multiple devices and storage locations. Files get out of sync, conflicts arise, and there is no simple, reliable tool that handles all storage targets under a single interface with clear conflict visibility.

## Solution

A desktop application built with Go and Wails that:

- Organizes sync jobs into **catalogs** (named groups of source/destination pairs with rules)
- Compares files using configurable strategies (size, date, or checksum)
- Shows users exactly what will change before committing to any sync action
- Logs sync history and tracks per-file state in a local SQLite database to enable conflict detection

## Scope

### In Scope

- Local folder sync (bidirectional or one-way)
- External drive sync
- Network drive sync
- Cloud storage sync (AWS S3, Google Drive, Dropbox)
- Catalog management (create, edit, delete sync plans)
- Include/exclude filters (file types, folder names, specific files)
- Pre-sync review UI (see what will change before syncing)
- Sync progress display and activity logs
- Conflict detection via persisted file state database

### Out of Scope (Now)

- Scheduled / automatic sync (planned future feature)
- Real-time file watching / continuous sync
- Version history or file restore
- Collaboration or multi-user access

## Non-Goals

- This is not a cloud backup service
- This is not a version control system
- This is not a general-purpose file manager
