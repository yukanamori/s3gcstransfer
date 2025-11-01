package s3gcstransfer

import (
	"context"
	"io"
)

// MockSecretsManagerはテスト用に固定値またはエラーを返すSecretsManager実装です。
type MockSecretsManager struct {
	Secret string
	Err    error
}

// GetSecretValueは指定IDに対して固定の結果を返します。
func (m *MockSecretsManager) GetSecretValue(ctx context.Context, secretID string) (string, error) {
	if m.Err != nil {
		return "", m.Err
	}
	return m.Secret, nil
}

// MockS3Clientは任意の関数でGetObject/PutObjectを差し替えられるS3Client実装です。
type MockS3Client struct {
	GetObjectFn func(ctx context.Context, bucket string, key string) (io.ReadCloser, error)
	PutObjectFn func(ctx context.Context, bucket string, key string, body io.Reader) error
}

// GetObjectは設定された関数を呼び出すか、デフォルトで空データを返します。
func (m *MockS3Client) GetObject(ctx context.Context, bucket string, key string) (io.ReadCloser, error) {
	if m.GetObjectFn == nil {
		return io.NopCloser(nilReader{}), nil
	}
	return m.GetObjectFn(ctx, bucket, key)
}

// PutObjectは設定された関数を呼び出すか、入力を読み捨てて成功を返します。
func (m *MockS3Client) PutObject(ctx context.Context, bucket string, key string, body io.Reader) error {
	if m.PutObjectFn == nil {
		_, err := io.Copy(io.Discard, body)
		return err
	}
	return m.PutObjectFn(ctx, bucket, key, body)
}

// MockGCSClientは各操作を関数フィールドへ委譲するGCSClient実装です。
type MockGCSClient struct {
	ListObjectsFn    func(ctx context.Context, bucket string, prefix string) ([]ObjectInfo, error)
	DownloadObjectFn func(ctx context.Context, bucket string, object string, dst io.Writer) error
	UploadObjectFn   func(ctx context.Context, bucket string, object string, src io.Reader) error
	OpenReaderFn     func(ctx context.Context, bucket string, object string) (io.ReadCloser, error)
	CloseFn          func() error
}

func (m *MockGCSClient) ListObjects(ctx context.Context, bucket string, prefix string) ([]ObjectInfo, error) {
	if m.ListObjectsFn == nil {
		return nil, nil
	}
	return m.ListObjectsFn(ctx, bucket, prefix)
}

func (m *MockGCSClient) DownloadObject(ctx context.Context, bucket string, object string, dst io.Writer) error {
	if m.DownloadObjectFn == nil {
		return nil
	}
	return m.DownloadObjectFn(ctx, bucket, object, dst)
}

func (m *MockGCSClient) UploadObject(ctx context.Context, bucket string, object string, src io.Reader) error {
	if m.UploadObjectFn == nil {
		_, err := io.Copy(io.Discard, src)
		return err
	}
	return m.UploadObjectFn(ctx, bucket, object, src)
}

func (m *MockGCSClient) OpenReader(ctx context.Context, bucket string, object string) (io.ReadCloser, error) {
	if m.OpenReaderFn == nil {
		return io.NopCloser(nilReader{}), nil
	}
	return m.OpenReaderFn(ctx, bucket, object)
}

func (m *MockGCSClient) Close() error {
	if m.CloseFn == nil {
		return nil
	}
	return m.CloseFn()
}

type nilReader struct{}

func (nilReader) Read([]byte) (int, error) {
	return 0, io.EOF
}
