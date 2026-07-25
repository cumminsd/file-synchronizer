package port

import "time"

type Catalog struct {
	ID              int64
	Name            string
	Description     string
	SyncMode        string
	CaseSensitivity string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type Mapping struct {
	ID                 int64
	CatalogID          int64
	Name               string
	SourceType         string
	SourcePath         string
	DestinationType    string
	DestinationPath    string
	ComparisonStrategy string
	IsActive           bool
	SortOrder          int
}

type FilterRule struct {
	ID          int64
	MappingID   *int64
	CatalogID   *int64
	Mode        string
	Pattern     string
	Kind        string
	Description string
	Enabled     bool
	SortOrder   int
}

type FileState struct {
	MappingID    int64
	Side         string
	RelativePath string
	SizeBytes    int64
	LastModified time.Time
	Checksum     *string
	SyncedAt     time.Time
}

type PreviewItem struct {
	ID                   int64
	PreviewID            string
	MappingID            int64
	RelativePath         string
	Status               string
	ProposedAction       string
	ChosenAction         string
	SizeBytes            int64
	SourceSizeBytes      int64
	DestinationSizeBytes int64
	SourceModified       *time.Time
	DestinationModified  *time.Time
	Detail               string
}

type StatePort interface {
	// Catalog management
	CreateCatalog(c Catalog) (int64, error)
	GetCatalog(id int64) (*Catalog, error)
	UpdateCatalog(c Catalog) error
	DeleteCatalog(id int64) error
	ListCatalogs() ([]Catalog, error)

	// Mapping management
	CreateMapping(m Mapping) (int64, error)
	UpdateMapping(m Mapping) error
	DeleteMapping(id int64) error
	GetMappingsForCatalog(catalogID int64) ([]Mapping, error)
	GetMapping(id int64) (*Mapping, error)

	// Filter management
	GetGlobalExcludes() ([]FilterRule, error)
	GetFiltersForCatalog(catalogID int64) ([]FilterRule, error)
	GetFiltersForMapping(mappingID int64) ([]FilterRule, error)
	SaveFiltersForCatalog(catalogID int64, filters []FilterRule) error
	SaveFiltersForMapping(mappingID int64, filters []FilterRule) error
	SaveGlobalExcludes(filters []FilterRule) error

	// File State management
	GetFileState(mappingID int64, side string, relativePath string) (*FileState, error)
	GetAllFileStates(mappingID int64) ([]FileState, error)
	SaveFileState(state FileState) error
	SaveFileStates(states []FileState) error
	DeleteFileState(mappingID int64, side string, relativePath string) error

	// Preview management
	SavePreviewItems(items []PreviewItem) error
	GetPreviewItems(previewID string, offset, limit int) ([]PreviewItem, error)
	GetMappingsInPreview(previewID string) ([]int64, error)
	GetSyncTotals(previewID string) (int, int, int64, error)
	GetPreviewItemsByMapping(previewID string, mappingID int64, offset, limit int) ([]PreviewItem, error)
	UpdatePreviewItemAction(id int64, action string) error
	UpdatePreviewItemActions(actions map[int64]string) error
	DeletePreview(previewID string) error

	// App Settings
	GetSetting(key string) (string, error)
	SetSetting(key string, value string) error
	GetAllSettings() (map[string]string, error)
}
