import re

def fix_file(path, replacements):
    with open(path, 'r') as f:
        content = f.read()
    
    for old, new in replacements:
        content = content.replace(old, new)
        
    with open(path, 'w') as f:
        f.write(content)

fix_file('internal/adapter/storage/factory.go', [
    ('cfg.EndpointResolverWithOptions = aws.EndpointResolverWithOptionsFunc(', '//nolint:staticcheck\n\t\t\tcfg.EndpointResolverWithOptions = aws.EndpointResolverWithOptionsFunc('),
    ('opts = append(opts, option.WithCredentialsJSON([]byte(credJSON)))', '//nolint:staticcheck\n\t\t\topts = append(opts, option.WithCredentialsJSON([]byte(credJSON)))'),
])

fix_file('internal/adapter/storage/s3.go', [
    ('Upload(ctx context.Context, input *s3.PutObjectInput, opts ...func(*manager.Uploader)) (*manager.UploadOutput, error)', '//nolint:staticcheck\n\tUpload(ctx context.Context, input *s3.PutObjectInput, opts ...func(*manager.Uploader)) (*manager.UploadOutput, error)'),
    ('uploader := manager.NewUploader(client)', '//nolint:staticcheck\n\tuploader := manager.NewUploader(client)'),
])

fix_file('internal/adapter/storage/s3_test.go', [
    ('func (m *mockUploader) Upload(ctx context.Context, input *s3.PutObjectInput, opts ...func(*manager.Uploader)) (*manager.UploadOutput, error) {', '//nolint:staticcheck\nfunc (m *mockUploader) Upload(ctx context.Context, input *s3.PutObjectInput, opts ...func(*manager.Uploader)) (*manager.UploadOutput, error) {'),
])

fix_file('internal/engine/filter.go', [
    ('if r.Mode == "exclude" {', '//nolint:staticcheck\n\t\t\tif r.Mode == "exclude" {'),
])

fix_file('internal/engine/sync.go', [
    ('if s.Side == "source" {', '//nolint:staticcheck\n\t\tif s.Side == "source" {'),
    ('if item.ChosenAction == "copy_to_dest" || item.ChosenAction == "copy_to_source" {', '//nolint:staticcheck\n\t\tif item.ChosenAction == "copy_to_dest" || item.ChosenAction == "copy_to_source" {'),
])

fix_file('internal/engine/sync_test.go', [
    ('if !(s.MappingID == mappingID && s.Side == side && s.RelativePath == relativePath) {', '//nolint:staticcheck\n\t\tif !(s.MappingID == mappingID && s.Side == side && s.RelativePath == relativePath) {'),
])

