// Mock Wails JS bindings for browser-only preview
export function ListCatalogs() {
  return Promise.resolve([
    { id: 1, name: "Work Docs", description: "Sync work documents to Google Drive", sync_mode: "two_way", case_sensitivity: "sensitive" },
    { id: 2, name: "Photos Backup", description: "One-way backup to external drive", sync_mode: "one_way_source", case_sensitivity: "insensitive" }
  ]);
}

export function GetMappings(catalogID) {
  if (catalogID === 1) {
    return Promise.resolve([
      { id: 101, source_path: "/Users/me/Docs", destination_path: "gdrive://folder-123", comparison_strategy: "size_and_date" },
      { id: 102, source_path: "/Users/me/Projects", destination_path: "gdrive://folder-456", comparison_strategy: "checksum" }
    ]);
  }
  return Promise.resolve([
    { id: 103, source_path: "/Users/me/Photos", destination_path: "/Volumes/Backup/Photos", comparison_strategy: "size_and_date" }
  ]);
}

export function RunScan(catalogID) {
  return new Promise(resolve => setTimeout(() => resolve("preview-uuid-789"), 1000));
}

export function GetScanResults(previewID) {
  return Promise.resolve([
    { id: 1, relative_path: "Q3_Report.pdf", status: "different", proposed_action: "copy_to_dest", chosen_action: "copy_to_dest", size_bytes: 1048576 },
    { id: 2, relative_path: "budget_v2.xlsx", status: "conflict", proposed_action: "decide", chosen_action: "decide", size_bytes: 20480 },
    { id: 3, relative_path: "old_notes.txt", status: "deleted", proposed_action: "delete_dest", chosen_action: "delete_dest", size_bytes: 1024 },
    { id: 4, relative_path: "new_design.png", status: "new", proposed_action: "copy_to_dest", chosen_action: "copy_to_dest", size_bytes: 5000000 }
  ]);
}

export function Sync(previewID) {
  return new Promise(resolve => setTimeout(() => resolve("Sync completed successfully"), 2000));
}
