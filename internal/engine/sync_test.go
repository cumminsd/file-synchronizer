package engine_test

import (
	"bytes"
	"context"
	"io"
	"os"
	"testing"
	"time"

	"synchronizer/internal/engine"
	"synchronizer/internal/port"
)

// MockStorage is an in-memory implementation of port.StoragePort for testing
type MockStorage struct {
	Files   map[string]port.Entry
	Content map[string][]byte
}

func NewMockStorage() *MockStorage {
	return &MockStorage{
		Files:   make(map[string]port.Entry),
		Content: make(map[string][]byte),
	}
}

func (m *MockStorage) Capabilities() port.CompareCapabilities {
	return port.CompareCapabilities{ModifiedTime: true, ContentHash: false}
}

func (m *MockStorage) SetModTime(ctx context.Context, path string, mtime time.Time) error {
	if entry, ok := m.Files[path]; ok {
		entry.LastModified = mtime
		m.Files[path] = entry
	}
	return nil
}

func (m *MockStorage) Walk(ctx context.Context, shouldDescend func(string) bool) (<-chan port.Entry, <-chan error) {
	entries := make(chan port.Entry, len(m.Files))
	errs := make(chan error, 1)
	
	go func() {
		defer close(entries)
		defer close(errs)
		for _, e := range m.Files {
			entries <- e
		}
	}()
	return entries, errs
}

func (m *MockStorage) Stat(ctx context.Context, path string) (port.Entry, error) {
	if e, ok := m.Files[path]; ok {
		return e, nil
	}
	return port.Entry{}, os.ErrNotExist
}

type mockReadCloser struct {
	io.Reader
}

func (m *mockReadCloser) Close() error { return nil }

func (m *MockStorage) OpenReader(ctx context.Context, path string) (io.ReadCloser, error) {
	content, ok := m.Content[path]
	if !ok {
		return nil, os.ErrNotExist
	}
	return &mockReadCloser{bytes.NewReader(content)}, nil
}

type mockWriteCloser struct {
	path    string
	storage *MockStorage
	buffer  *bytes.Buffer
}

func (m *mockWriteCloser) Write(p []byte) (n int, err error) {
	return m.buffer.Write(p)
}

func (m *mockWriteCloser) Close() error {
	m.storage.Content[m.path] = m.buffer.Bytes()
	m.storage.Files[m.path] = port.Entry{
		RelativePath: m.path,
		Size:         int64(m.buffer.Len()),
		LastModified: time.Now(),
	}
	return nil
}

func (m *MockStorage) OpenWriter(ctx context.Context, path string) (io.WriteCloser, error) {
	return &mockWriteCloser{
		path:    path,
		storage: m,
		buffer:  new(bytes.Buffer),
	}, nil
}

func (m *MockStorage) DeleteFile(ctx context.Context, path string) error {
	delete(m.Files, path)
	delete(m.Content, path)
	return nil
}

func TestSyncEngine_ScanNewFile(t *testing.T) {
	source := NewMockStorage()
	dest := NewMockStorage()
	
	now := time.Now()
	
	// Setup: Source has one file, Dest is empty
	source.Files["new_file.txt"] = port.Entry{
		RelativePath: "new_file.txt",
		Size:         100,
		LastModified: now,
	}
	
	engine := engine.NewSyncEngine(&MockStatePort{})
	
	// Execute Scan
	preview, err := engine.Scan(context.Background(), source, dest, port.Mapping{
		ID: 1,
		ComparisonStrategy: "size_and_date",
	}, nil, "twoway", port.ScanOptions{})
	
	if err != nil {
		t.Fatalf("Scan failed: %v", err)
	}
	
	// Verify
	if len(preview) != 1 {
		t.Fatalf("expected 1 preview item, got %d", len(preview))
	}
	
	item := preview[0]
	if item.RelativePath != "new_file.txt" {
		t.Errorf("expected relative path new_file.txt, got %s", item.RelativePath)
	}
	if item.Status != "new" {
		t.Errorf("expected status 'new', got %s", item.Status)
	}
	if item.ProposedAction != "copy_to_dest" {
		t.Errorf("expected action 'copy_to_dest', got %s", item.ProposedAction)
	}
}

func TestSyncEngine_ScanModifiedFile(t *testing.T) {
	source := NewMockStorage()
	dest := NewMockStorage()
	
	oldTime := time.Now().Add(-2 * time.Hour)
	newTime := time.Now()
	
	// Setup: File exists on both sides, but source is newer and larger
	source.Files["doc.txt"] = port.Entry{
		RelativePath: "doc.txt",
		Size:         200,
		LastModified: newTime,
	}
	
	dest.Files["doc.txt"] = port.Entry{
		RelativePath: "doc.txt",
		Size:         100,
		LastModified: oldTime,
	}
	
	mockState := &MockStatePort{
		FileStates: []port.FileState{
			{MappingID: 0, Side: "source", RelativePath: "doc.txt", SizeBytes: 100, LastModified: oldTime},
			{MappingID: 0, Side: "dest", RelativePath: "doc.txt", SizeBytes: 100, LastModified: oldTime},
		},
	}
	e := engine.NewSyncEngine(mockState)
	preview, _ := e.Scan(context.Background(), source, dest, port.Mapping{
		ComparisonStrategy: "size_and_date",
	}, nil, "twoway", port.ScanOptions{})
	
	if len(preview) != 1 {
		t.Fatalf("expected 1 preview item, got %d", len(preview))
	}
	if preview[0].Status != "different" {
		t.Errorf("expected status 'different', got %s", preview[0].Status)
	}
	if preview[0].ProposedAction != "copy_to_dest" {
		t.Errorf("expected action 'copy_to_dest', got %s", preview[0].ProposedAction)
	}
}

func TestSyncEngine_ScanDeletedFile(t *testing.T) {
	source := NewMockStorage()
	dest := NewMockStorage()
	
	now := time.Now()
	
	// Setup: File missing in source, exists in dest
	dest.Files["old_file.txt"] = port.Entry{
		RelativePath: "old_file.txt",
		Size:         100,
		LastModified: now,
	}
	
	mockState := &MockStatePort{
		FileStates: []port.FileState{
			{MappingID: 0, Side: "source", RelativePath: "old_file.txt", SizeBytes: 100, LastModified: now},
			{MappingID: 0, Side: "dest", RelativePath: "old_file.txt", SizeBytes: 100, LastModified: now},
		},
	}
	e := engine.NewSyncEngine(mockState)
	preview, _ := e.Scan(context.Background(), source, dest, port.Mapping{}, nil, "twoway", port.ScanOptions{})
	
	if len(preview) != 1 {
		t.Fatalf("expected 1 preview item, got %d", len(preview))
	}
	if preview[0].Status != "deleted" {
		t.Errorf("expected status 'deleted', got %s", preview[0].Status)
	}
	if preview[0].ProposedAction != "delete_dest" {
		t.Errorf("expected action 'delete_dest', got %s", preview[0].ProposedAction)
	}
}

func TestSyncEngine_ScanUnchangedFile(t *testing.T) {
	source := NewMockStorage()
	dest := NewMockStorage()
	
	now := time.Now()
	
	// Setup: File identical on both sides
	entry := port.Entry{
		RelativePath: "same.txt",
		Size:         500,
		LastModified: now,
	}
	
	source.Files["same.txt"] = entry
	dest.Files["same.txt"] = entry
	
	mockState := &MockStatePort{
		FileStates: []port.FileState{
			{MappingID: 0, Side: "source", RelativePath: "same.txt", SizeBytes: 500, LastModified: now},
			{MappingID: 0, Side: "dest", RelativePath: "same.txt", SizeBytes: 500, LastModified: now},
		},
	}
	e := engine.NewSyncEngine(mockState)
	preview, _ := e.Scan(context.Background(), source, dest, port.Mapping{
		ComparisonStrategy: "size_and_date",
	}, nil, "twoway", port.ScanOptions{})
	
	// Unchanged files should now generate preview items
	if len(preview) != 1 {
		t.Fatalf("expected 1 preview item, got %d. Items: %+v", len(preview), preview)
	}
	if preview[0].Status != "unchanged" {
		t.Errorf("expected unchanged status, got %s", preview[0].Status)
	}
}

func TestSyncEngine_ExecuteCopyAndDeletes(t *testing.T) {
	source := NewMockStorage()
	dest := NewMockStorage()
	
	// Setup Source
	source.Content["new_file.txt"] = []byte("hello world")
	source.Files["new_file.txt"] = port.Entry{
		RelativePath: "new_file.txt",
		Size:         11,
		LastModified: time.Now(),
	}
	
	// Setup Dest
	dest.Content["old_file.txt"] = []byte("goodbye")
	dest.Files["old_file.txt"] = port.Entry{
		RelativePath: "old_file.txt",
		Size:         7,
		LastModified: time.Now(),
	}
	
	items := []port.PreviewItem{
		{
			RelativePath: "new_file.txt",
			ChosenAction: "copy_to_dest",
		},
		{
			RelativePath: "old_file.txt",
			ChosenAction: "delete_dest",
		},
	}
	
	e := engine.NewSyncEngine(&MockStatePort{})
	err := e.Execute(context.Background(), source, dest, items, port.ExecuteOptions{DryRun: false})
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}
	
	// Verify copy to dest
	if string(dest.Content["new_file.txt"]) != "hello world" {
		t.Errorf("expected 'hello world' in dest, got %q", string(dest.Content["new_file.txt"]))
	}
	
	// Verify delete from dest
	if _, exists := dest.Files["old_file.txt"]; exists {
		t.Errorf("expected old_file.txt to be deleted from dest")
	}
}

func TestSyncEngine_ExecuteDryRun(t *testing.T) {
	source := NewMockStorage()
	dest := NewMockStorage()
	
	source.Content["file.txt"] = []byte("source")
	dest.Content["file.txt"] = []byte("dest")
	
	items := []port.PreviewItem{
		{
			RelativePath: "file.txt",
			ChosenAction: "copy_to_dest",
		},
	}
	
	var progressCalls []string
	onProgress := func(item port.PreviewItem, err error) {
		progressCalls = append(progressCalls, item.RelativePath)
	}
	
	e := engine.NewSyncEngine(&MockStatePort{})
	err := e.Execute(context.Background(), source, dest, items, port.ExecuteOptions{
		DryRun:     true,
		OnProgress: onProgress,
	})
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}
	
	// Verify NOTHING changed
	if string(dest.Content["file.txt"]) != "dest" {
		t.Errorf("expected dest file to remain unchanged in dry run")
	}
	
	// Verify callback fired
	if len(progressCalls) != 1 || progressCalls[0] != "file.txt" {
		t.Errorf("expected OnProgress to be called for file.txt, got %v", progressCalls)
	}
}

func TestSyncEngine_ExecuteOrdering(t *testing.T) {
	source := NewMockStorage()
	dest := NewMockStorage()

	// Add files to mock storage
	source.Files["new.txt"] = port.Entry{RelativePath: "new.txt", Size: 100}
	source.Content["new.txt"] = []byte("new content")

	dest.Files["old.txt"] = port.Entry{RelativePath: "old.txt", Size: 200}
	dest.Content["old.txt"] = []byte("old content")

	items := []port.PreviewItem{
		{
			RelativePath:   "new.txt",
			ChosenAction:   "copy_to_dest",
		},
		{
			RelativePath:   "old.txt",
			ChosenAction:   "delete_dest",
		},
	}

	var executionOrder []string
	onProgress := func(item port.PreviewItem, err error) {
		executionOrder = append(executionOrder, item.ChosenAction)
	}

	e := engine.NewSyncEngine(&MockStatePort{})
	err := e.Execute(context.Background(), source, dest, items, port.ExecuteOptions{
		DryRun:     true, // We only care about order in this test
		OnProgress: onProgress,
	})
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}

	if len(executionOrder) != 2 {
		t.Fatalf("expected 2 execution steps, got %d", len(executionOrder))
	}

	if executionOrder[0] != "delete_dest" {
		t.Errorf("expected first action to be delete_dest, got %s", executionOrder[0])
	}
	if executionOrder[1] != "copy_to_dest" {
		t.Errorf("expected second action to be copy_to_dest, got %s", executionOrder[1])
	}
}

// MockStatePort is an in-memory implementation of port.StatePort
type MockStatePort struct {
	FileStates []port.FileState
}

func (m *MockStatePort) GetAllFileStates(mappingID int64) ([]port.FileState, error) {
	var res []port.FileState
	for _, s := range m.FileStates {
		if s.MappingID == mappingID {
			res = append(res, s)
		}
	}
	return res, nil
}
func (m *MockStatePort) SaveFileStates(states []port.FileState) error {
	m.FileStates = append(m.FileStates, states...)
	return nil
}
func (m *MockStatePort) DeleteFileState(mappingID int64, side string, relativePath string) error {
	var filtered []port.FileState
	for _, s := range m.FileStates {
		//nolint:staticcheck
		if !(s.MappingID == mappingID && s.Side == side && s.RelativePath == relativePath) {
			filtered = append(filtered, s)
		}
	}
	m.FileStates = filtered
	return nil
}

// Dummy implement the rest of port.StatePort so it compiles:
func (m *MockStatePort) CreateCatalog(c port.Catalog) (int64, error) { return 0, nil }
func (m *MockStatePort) GetCatalog(id int64) (*port.Catalog, error) { return nil, nil }
func (m *MockStatePort) UpdateCatalog(c port.Catalog) error { return nil }
func (m *MockStatePort) DeleteCatalog(id int64) error { return nil }
func (m *MockStatePort) ListCatalogs() ([]port.Catalog, error) { return nil, nil }
func (m *MockStatePort) CreateMapping(mapping port.Mapping) (int64, error) { return 0, nil }
func (m *MockStatePort) UpdateMapping(mapping port.Mapping) error { return nil }
func (m *MockStatePort) DeleteMapping(id int64) error { return nil }
func (m *MockStatePort) GetMappingsForCatalog(catalogID int64) ([]port.Mapping, error) { return nil, nil }
func (m *MockStatePort) GetMapping(id int64) (*port.Mapping, error) { return nil, nil }
func (m *MockStatePort) GetGlobalExcludes() ([]port.FilterRule, error) { return nil, nil }
func (m *MockStatePort) GetFiltersForCatalog(catalogID int64) ([]port.FilterRule, error) { return nil, nil }
func (m *MockStatePort) GetFiltersForMapping(mappingID int64) ([]port.FilterRule, error) { return nil, nil }
func (m *MockStatePort) SaveFiltersForCatalog(catalogID int64, filters []port.FilterRule) error { return nil }
func (m *MockStatePort) SaveFiltersForMapping(mappingID int64, filters []port.FilterRule) error { return nil }
func (m *MockStatePort) SaveGlobalExcludes(filters []port.FilterRule) error { return nil }
func (m *MockStatePort) GetFileState(mappingID int64, side string, relativePath string) (*port.FileState, error) { return nil, nil }
func (m *MockStatePort) SaveFileState(state port.FileState) error { return nil }
func (m *MockStatePort) SavePreviewItems(items []port.PreviewItem) error { return nil }
func (m *MockStatePort) GetPreviewItems(previewID string, offset, limit int) ([]port.PreviewItem, error) {
	return nil, nil
}
func (m *MockStatePort) GetMappingsInPreview(previewID string) ([]int64, error) { return nil, nil }
func (m *MockStatePort) GetSyncTotals(previewID string) (int, int, int64, error) { return 0, 0, 0, nil }
func (m *MockStatePort) GetPreviewItemsByMapping(previewID string, mappingID int64, offset, limit int) ([]port.PreviewItem, error) {
	return nil, nil
}
func (m *MockStatePort) UpdatePreviewItemAction(id int64, action string) error { return nil }
func (m *MockStatePort) UpdatePreviewItemActions(actions map[int64]string) error { return nil }
func (m *MockStatePort) DeletePreview(previewID string) error { return nil }
func (m *MockStatePort) GetSetting(key string) (string, error) { return "", nil }
func (m *MockStatePort) SetSetting(key, value string) error { return nil }
func (m *MockStatePort) GetAllSettings() (map[string]string, error) { return nil, nil }
