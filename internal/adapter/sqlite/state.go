package sqlite

import (
	"database/sql"
	"fmt"
	"time"

	"synchronizer/internal/port"
)

type StateAdapter struct {
	db *sql.DB
}

func NewStateAdapter(db *sql.DB) *StateAdapter {
	return &StateAdapter{db: db}
}

// -- Catalog Management --

func (a *StateAdapter) CreateCatalog(c port.Catalog) (int64, error) {
	query := `INSERT INTO catalog (name, description, sync_mode, case_sensitivity) 
	          VALUES (?, ?, ?, ?)`
	res, err := a.db.Exec(query, c.Name, c.Description, c.SyncMode, c.CaseSensitivity)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (a *StateAdapter) GetCatalog(id int64) (*port.Catalog, error) {
	query := `SELECT id, name, description, sync_mode, case_sensitivity, created_at, updated_at 
	          FROM catalog WHERE id = ?`
	row := a.db.QueryRow(query, id)
	
	var c port.Catalog
	var created, updated string
	err := row.Scan(&c.ID, &c.Name, &c.Description, &c.SyncMode, &c.CaseSensitivity, &created, &updated)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	c.CreatedAt, _ = time.Parse(time.RFC3339, created)
	c.UpdatedAt, _ = time.Parse(time.RFC3339, updated)
	return &c, nil
}

func (a *StateAdapter) UpdateCatalog(c port.Catalog) error {
	query := `UPDATE catalog SET name = ?, description = ?, sync_mode = ?, case_sensitivity = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`
	_, err := a.db.Exec(query, c.Name, c.Description, c.SyncMode, c.CaseSensitivity, c.ID)
	return err
}

func (a *StateAdapter) DeleteCatalog(id int64) error {
	_, err := a.db.Exec(`DELETE FROM catalog WHERE id = ?`, id)
	return err
}

func (a *StateAdapter) ListCatalogs() ([]port.Catalog, error) {
	query := `SELECT id, name, description, sync_mode, case_sensitivity, created_at, updated_at 
	          FROM catalog ORDER BY name ASC`
	rows, err := a.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close() //nolint:errcheck

	var catalogs []port.Catalog
	for rows.Next() {
		var c port.Catalog
		var created, updated string
		if err := rows.Scan(&c.ID, &c.Name, &c.Description, &c.SyncMode, &c.CaseSensitivity, &created, &updated); err != nil {
			return nil, err
		}
		c.CreatedAt, _ = time.Parse(time.RFC3339, created)
		c.UpdatedAt, _ = time.Parse(time.RFC3339, updated)
		catalogs = append(catalogs, c)
	}
	return catalogs, nil
}

// -- Mapping Management --

func (a *StateAdapter) CreateMapping(m port.Mapping) (int64, error) {
	query := `INSERT INTO mapping (catalog_id, name, source_type, source_path, destination_type, destination_path, comparison_strategy, is_active, sort_order) 
	          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	result, err := a.db.Exec(query, m.CatalogID, m.Name, m.SourceType, m.SourcePath, m.DestinationType, m.DestinationPath, m.ComparisonStrategy, m.IsActive, m.SortOrder)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (a *StateAdapter) UpdateMapping(m port.Mapping) error {
	query := `UPDATE mapping 
	          SET catalog_id = ?, name = ?, source_type = ?, source_path = ?, destination_type = ?, destination_path = ?, comparison_strategy = ?, is_active = ?, sort_order = ?
	          WHERE id = ?`
	_, err := a.db.Exec(query, m.CatalogID, m.Name, m.SourceType, m.SourcePath, m.DestinationType, m.DestinationPath, m.ComparisonStrategy, m.IsActive, m.SortOrder, m.ID)
	return err
}

func (a *StateAdapter) DeleteMapping(id int64) error {
	_, err := a.db.Exec(`DELETE FROM mapping WHERE id = ?`, id)
	return err
}

func (a *StateAdapter) GetMappingsForCatalog(catalogID int64) ([]port.Mapping, error) {
	query := `SELECT id, catalog_id, name, source_type, source_path, destination_type, destination_path, comparison_strategy, is_active, sort_order
	          FROM mapping WHERE catalog_id = ? ORDER BY sort_order ASC, id ASC`
	rows, err := a.db.Query(query, catalogID)
	if err != nil {
		return nil, err
	}
	defer rows.Close() //nolint:errcheck

	var mappings []port.Mapping
	for rows.Next() {
		var m port.Mapping
		if err := rows.Scan(&m.ID, &m.CatalogID, &m.Name, &m.SourceType, &m.SourcePath, &m.DestinationType, &m.DestinationPath, &m.ComparisonStrategy, &m.IsActive, &m.SortOrder); err != nil {
			return nil, err
		}
		mappings = append(mappings, m)
	}
	return mappings, nil
}

func (a *StateAdapter) GetMapping(id int64) (*port.Mapping, error) {
	query := `SELECT id, catalog_id, name, source_type, source_path, destination_type, destination_path, comparison_strategy, is_active, sort_order 
	          FROM mapping 
	          WHERE id = ?`
	
	row := a.db.QueryRow(query, id)
	var m port.Mapping
	err := row.Scan(&m.ID, &m.CatalogID, &m.Name, &m.SourceType, &m.SourcePath, &m.DestinationType, &m.DestinationPath, &m.ComparisonStrategy, &m.IsActive, &m.SortOrder)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("mapping not found")
		}
		return nil, err
	}
	return &m, nil
}

// -- Filter Management --

func (a *StateAdapter) GetGlobalExcludes() ([]port.FilterRule, error) {
	query := `SELECT id, mapping_id, catalog_id, mode, pattern, kind, description, enabled, sort_order 
	          FROM filter_rule WHERE mapping_id IS NULL AND catalog_id IS NULL ORDER BY sort_order ASC`
	return a.queryFilters(query)
}

func (a *StateAdapter) GetFiltersForCatalog(catalogID int64) ([]port.FilterRule, error) {
	query := `SELECT id, mapping_id, catalog_id, mode, pattern, kind, description, enabled, sort_order 
	          FROM filter_rule WHERE catalog_id = ? ORDER BY sort_order ASC`
	return a.queryFilters(query, catalogID)
}

func (a *StateAdapter) GetFiltersForMapping(mappingID int64) ([]port.FilterRule, error) {
	query := `SELECT id, mapping_id, catalog_id, mode, pattern, kind, description, enabled, sort_order 
	          FROM filter_rule WHERE mapping_id = ? ORDER BY sort_order ASC`
	return a.queryFilters(query, mappingID)
}

func (a *StateAdapter) queryFilters(query string, args ...interface{}) ([]port.FilterRule, error) {
	rows, err := a.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close() //nolint:errcheck

	var filters []port.FilterRule
	for rows.Next() {
		var f port.FilterRule
		if err := rows.Scan(&f.ID, &f.MappingID, &f.CatalogID, &f.Mode, &f.Pattern, &f.Kind, &f.Description, &f.Enabled, &f.SortOrder); err != nil {
			return nil, err
		}
		filters = append(filters, f)
	}
	return filters, nil
}

// SaveFiltersForMapping deletes all existing filters for a mapping and inserts the new ones.
func (s *StateAdapter) SaveFiltersForMapping(mappingID int64, filters []port.FilterRule) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	
	// Delete existing
	if _, err := tx.Exec(`DELETE FROM filter_rule WHERE mapping_id = ?`, mappingID); err != nil {
		tx.Rollback() //nolint:errcheck
		return fmt.Errorf("failed to delete existing filters: %w", err)
	}

	// Insert new
	stmt, err := tx.Prepare(`INSERT INTO filter_rule (mapping_id, catalog_id, mode, pattern, kind, description, enabled, sort_order) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		tx.Rollback() //nolint:errcheck
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close() //nolint:errcheck

	for i, f := range filters {
		_, err := stmt.Exec(mappingID, nil, f.Mode, f.Pattern, f.Kind, f.Description, 1, i)
		if err != nil {
			tx.Rollback() //nolint:errcheck
			return fmt.Errorf("failed to insert filter: %w", err)
		}
	}

	return tx.Commit()
}

// SaveFiltersForCatalog deletes all existing filters for a catalog and inserts the new ones.
func (s *StateAdapter) SaveFiltersForCatalog(catalogID int64, filters []port.FilterRule) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	
	// Delete existing
	if _, err := tx.Exec(`DELETE FROM filter_rule WHERE catalog_id = ?`, catalogID); err != nil {
		tx.Rollback() //nolint:errcheck
		return fmt.Errorf("failed to delete existing filters: %w", err)
	}

	// Insert new
	stmt, err := tx.Prepare(`INSERT INTO filter_rule (mapping_id, catalog_id, mode, pattern, kind, description, enabled, sort_order) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		tx.Rollback() //nolint:errcheck
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close() //nolint:errcheck

	for i, f := range filters {
		_, err := stmt.Exec(nil, catalogID, f.Mode, f.Pattern, f.Kind, f.Description, 1, i)
		if err != nil {
			tx.Rollback() //nolint:errcheck
			return fmt.Errorf("failed to insert filter: %w", err)
		}
	}

	return tx.Commit()
}

func (s *StateAdapter) SaveGlobalExcludes(filters []port.FilterRule) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	
	if _, err := tx.Exec(`DELETE FROM filter_rule WHERE mapping_id IS NULL AND catalog_id IS NULL`); err != nil {
		tx.Rollback() //nolint:errcheck
		return fmt.Errorf("failed to delete existing global excludes: %w", err)
	}

	stmt, err := tx.Prepare(`INSERT INTO filter_rule (mapping_id, catalog_id, mode, pattern, kind, description, enabled, sort_order) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		tx.Rollback() //nolint:errcheck
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close() //nolint:errcheck

	for i, f := range filters {
		_, err := stmt.Exec(nil, nil, f.Mode, f.Pattern, f.Kind, f.Description, 1, i)
		if err != nil {
			tx.Rollback() //nolint:errcheck
			return fmt.Errorf("failed to insert global filter: %w", err)
		}
	}

	return tx.Commit()
}

// -- File State Management --

func (a *StateAdapter) GetFileState(mappingID int64, side string, relativePath string) (*port.FileState, error) {
	query := `SELECT mapping_id, side, relative_path, size_bytes, last_modified, checksum, synced_at 
	          FROM file_state WHERE mapping_id = ? AND side = ? AND relative_path = ?`
	row := a.db.QueryRow(query, mappingID, side, relativePath)

	var s port.FileState
	var modified, synced string
	err := row.Scan(&s.MappingID, &s.Side, &s.RelativePath, &s.SizeBytes, &modified, &s.Checksum, &synced)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	s.LastModified, _ = time.Parse(time.RFC3339, modified)
	s.SyncedAt, _ = time.Parse(time.RFC3339, synced)
	return &s, nil
}

func (a *StateAdapter) GetAllFileStates(mappingID int64) ([]port.FileState, error) {
	query := `SELECT side, relative_path, size_bytes, last_modified, checksum, synced_at 
	          FROM file_state WHERE mapping_id = ?`
	rows, err := a.db.Query(query, mappingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close() //nolint:errcheck

	var states []port.FileState
	for rows.Next() {
		var s port.FileState
		s.MappingID = mappingID
		var modified, synced string
		if err := rows.Scan(&s.Side, &s.RelativePath, &s.SizeBytes, &modified, &s.Checksum, &synced); err != nil {
			return nil, err
		}
		s.LastModified, _ = time.Parse(time.RFC3339, modified)
		s.SyncedAt, _ = time.Parse(time.RFC3339, synced)
		states = append(states, s)
	}
	return states, nil
}

func (a *StateAdapter) SaveFileState(state port.FileState) error {
	query := `INSERT INTO file_state (mapping_id, side, relative_path, size_bytes, last_modified, checksum, synced_at) 
	          VALUES (?, ?, ?, ?, ?, ?, ?)
	          ON CONFLICT(mapping_id, side, relative_path) DO UPDATE SET 
	          size_bytes=excluded.size_bytes, 
	          last_modified=excluded.last_modified, 
	          checksum=excluded.checksum, 
	          synced_at=excluded.synced_at`
	
	modTime := state.LastModified.Format(time.RFC3339)
	syncTime := state.SyncedAt.Format(time.RFC3339)
	
	_, err := a.db.Exec(query, state.MappingID, state.Side, state.RelativePath, state.SizeBytes, modTime, state.Checksum, syncTime)
	return err
}

func (a *StateAdapter) SaveFileStates(states []port.FileState) error {
	if len(states) == 0 {
		return nil
	}
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck

	query := `INSERT INTO file_state (mapping_id, side, relative_path, size_bytes, last_modified, checksum, synced_at) 
	          VALUES (?, ?, ?, ?, ?, ?, ?)
	          ON CONFLICT(mapping_id, side, relative_path) DO UPDATE SET 
	          size_bytes=excluded.size_bytes, 
	          last_modified=excluded.last_modified, 
	          checksum=excluded.checksum, 
	          synced_at=excluded.synced_at`
	
	stmt, err := tx.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close() //nolint:errcheck

	for _, state := range states {
		modTime := state.LastModified.Format(time.RFC3339)
		syncTime := state.SyncedAt.Format(time.RFC3339)
		if _, err := stmt.Exec(state.MappingID, state.Side, state.RelativePath, state.SizeBytes, modTime, state.Checksum, syncTime); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (a *StateAdapter) DeleteFileState(mappingID int64, side string, relativePath string) error {
	query := `DELETE FROM file_state WHERE mapping_id = ? AND side = ? AND relative_path = ?`
	_, err := a.db.Exec(query, mappingID, side, relativePath)
	return err
}

// -- Preview Management --

func (a *StateAdapter) SavePreviewItems(items []port.PreviewItem) error {
	if len(items) == 0 {
		return nil
	}
	
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	
	query := `INSERT INTO preview_item (preview_id, mapping_id, relative_path, status, proposed_action, chosen_action, size_bytes, source_size_bytes, destination_size_bytes, source_modified, destination_modified, detail) 
	          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	stmt, err := tx.Prepare(query)
	if err != nil {
		tx.Rollback() //nolint:errcheck
		return err
	}
	defer stmt.Close() //nolint:errcheck
	
	for _, item := range items {
		var srcMod, dstMod *string
		if item.SourceModified != nil {
			s := item.SourceModified.Format(time.RFC3339)
			srcMod = &s
		}
		if item.DestinationModified != nil {
			s := item.DestinationModified.Format(time.RFC3339)
			dstMod = &s
		}
		
		_, err = stmt.Exec(item.PreviewID, item.MappingID, item.RelativePath, item.Status, item.ProposedAction, item.ChosenAction, item.SizeBytes, item.SourceSizeBytes, item.DestinationSizeBytes, srcMod, dstMod, item.Detail)
		if err != nil {
			tx.Rollback() //nolint:errcheck
			return err
		}
	}
	
	return tx.Commit()
}

func (a *StateAdapter) GetPreviewItems(previewID string, offset, limit int) ([]port.PreviewItem, error) {
	query := `SELECT id, preview_id, mapping_id, relative_path, status, proposed_action, chosen_action, size_bytes, source_size_bytes, destination_size_bytes, source_modified, destination_modified, detail 
	          FROM preview_item WHERE preview_id = ? 
	          ORDER BY mapping_id ASC, relative_path ASC LIMIT ? OFFSET ?`
	rows, err := a.db.Query(query, previewID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close() //nolint:errcheck

	var items []port.PreviewItem
	for rows.Next() {
		var p port.PreviewItem
		var srcMod, dstMod *string
		if err := rows.Scan(&p.ID, &p.PreviewID, &p.MappingID, &p.RelativePath, &p.Status, &p.ProposedAction, &p.ChosenAction, &p.SizeBytes, &p.SourceSizeBytes, &p.DestinationSizeBytes, &srcMod, &dstMod, &p.Detail); err != nil {
			return nil, err
		}
		if srcMod != nil {
			t, _ := time.Parse(time.RFC3339, *srcMod)
			p.SourceModified = &t
		}
		if dstMod != nil {
			t, _ := time.Parse(time.RFC3339, *dstMod)
			p.DestinationModified = &t
		}
		items = append(items, p)
	}
	return items, nil
}

func (a *StateAdapter) GetMappingsInPreview(previewID string) ([]int64, error) {
	query := `SELECT DISTINCT mapping_id FROM preview_item WHERE preview_id = ? ORDER BY mapping_id ASC`
	rows, err := a.db.Query(query, previewID)
	if err != nil {
		return nil, err
	}
	defer rows.Close() //nolint:errcheck

	var mappings []int64
	for rows.Next() {
		var mID int64
		if err := rows.Scan(&mID); err != nil {
			return nil, err
		}
		mappings = append(mappings, mID)
	}
	return mappings, nil
}

func (a *StateAdapter) GetSyncTotals(previewID string) (int, int, int64, error) {
	query := `SELECT 
		COUNT(*),
		COALESCE(SUM(CASE WHEN chosen_action IN ('copy_to_dest', 'copy_to_source', 'delete_dest', 'delete_source') THEN 1 ELSE 0 END), 0),
		COALESCE(SUM(CASE WHEN chosen_action IN ('copy_to_dest', 'copy_to_source') THEN size_bytes ELSE 0 END), 0)
	FROM preview_item 
	WHERE preview_id = ?`
	
	var totalScanned int
	var totalItems int
	var totalBytes int64
	
	err := a.db.QueryRow(query, previewID).Scan(&totalScanned, &totalItems, &totalBytes)
	return totalScanned, totalItems, totalBytes, err
}

func (a *StateAdapter) GetPreviewItemsByMapping(previewID string, mappingID int64, offset, limit int) ([]port.PreviewItem, error) {
	query := `SELECT id, preview_id, mapping_id, relative_path, status, proposed_action, chosen_action, size_bytes, source_size_bytes, destination_size_bytes, source_modified, destination_modified, detail 
	          FROM preview_item 
	          WHERE preview_id = ? AND mapping_id = ? AND chosen_action NOT IN ('skip', 'conflict')
	          ORDER BY CASE WHEN chosen_action LIKE 'delete%' THEN 1 ELSE 0 END DESC, relative_path ASC 
	          LIMIT ? OFFSET ?`
	rows, err := a.db.Query(query, previewID, mappingID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close() //nolint:errcheck

	var items []port.PreviewItem
	for rows.Next() {
		var p port.PreviewItem
		var srcMod, dstMod *string
		if err := rows.Scan(&p.ID, &p.PreviewID, &p.MappingID, &p.RelativePath, &p.Status, &p.ProposedAction, &p.ChosenAction, &p.SizeBytes, &p.SourceSizeBytes, &p.DestinationSizeBytes, &srcMod, &dstMod, &p.Detail); err != nil {
			return nil, err
		}
		if srcMod != nil {
			t, _ := time.Parse(time.RFC3339, *srcMod)
			p.SourceModified = &t
		}
		if dstMod != nil {
			t, _ := time.Parse(time.RFC3339, *dstMod)
			p.DestinationModified = &t
		}
		items = append(items, p)
	}
	return items, nil
}

func (a *StateAdapter) DeletePreview(previewID string) error {
	query := `DELETE FROM preview_item WHERE preview_id = ?`
	_, err := a.db.Exec(query, previewID)
	return err
}

func (a *StateAdapter) UpdatePreviewItemAction(id int64, action string) error {
	query := `UPDATE preview_item SET chosen_action = ? WHERE id = ?`
	_, err := a.db.Exec(query, action, id)
	return err
}

func (a *StateAdapter) UpdatePreviewItemActions(actions map[int64]string) error {
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	
	stmt, err := tx.Prepare(`UPDATE preview_item SET chosen_action = ? WHERE id = ?`)
	if err != nil {
		tx.Rollback() //nolint:errcheck
		return err
	}
	defer stmt.Close() //nolint:errcheck

	for id, action := range actions {
		if _, err := stmt.Exec(action, id); err != nil {
			tx.Rollback() //nolint:errcheck
			return err
		}
	}
	
	return tx.Commit()
}

// -- Settings Management --

func (a *StateAdapter) GetSetting(key string) (string, error) {
	var value string
	err := a.db.QueryRow("SELECT value FROM app_setting WHERE key = ?", key).Scan(&value)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", nil // Not found is not an error, just return empty string
		}
		return "", err
	}
	return value, nil
}

func (a *StateAdapter) SetSetting(key string, value string) error {
	_, err := a.db.Exec(`
		INSERT INTO app_setting (key, value, updated_at) 
		VALUES (?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(key) DO UPDATE SET 
		value = excluded.value, 
		updated_at = CURRENT_TIMESTAMP
	`, key, value)
	return err
}

func (a *StateAdapter) GetAllSettings() (map[string]string, error) {
	rows, err := a.db.Query("SELECT key, value FROM app_setting")
	if err != nil {
		return nil, err
	}
	defer rows.Close() //nolint:errcheck

	settings := make(map[string]string)
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return nil, err
		}
		settings[key] = value
	}
	return settings, nil
}
