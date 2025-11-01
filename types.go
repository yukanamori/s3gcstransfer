package s3gcstransfer

import (
	"context"
	"io"
	"time"
)

// ObjectInfoはGCS上のオブジェクト情報を表します。
type ObjectInfo struct {
	Name        string
	Size        int64
	Updated     time.Time
	ContentType string
	ETag        string
	Metadata    map[string]string
}

// SecretsManagerはシークレットIDを指定して値を取得するためのインターフェースです。
type SecretsManager interface {
	GetSecretValue(ctx context.Context, secretID string) (string, error)
}

// S3Clientはライブラリが必要とする最小限のS3操作（取得と保存）を提供します。
type S3Client interface {
	GetObject(ctx context.Context, bucket string, key string) (io.ReadCloser, error)
	PutObject(ctx context.Context, bucket string, key string, body io.Reader) error
}

// GCSClientはGCSとのやり取りに必要な操作を定義します。
type GCSClient interface {
	ListObjects(ctx context.Context, bucket string, prefix string) ([]ObjectInfo, error)
	DownloadObject(ctx context.Context, bucket string, object string, dst io.Writer) error
	UploadObject(ctx context.Context, bucket string, object string, src io.Reader) error
	OpenReader(ctx context.Context, bucket string, object string) (io.ReadCloser, error)
	Close() error
}

// GCSFactoryはサービスアカウント認証情報からGCSClientを生成します。
type GCSFactory func(ctx context.Context, credentialsJSON []byte) (GCSClient, error)
