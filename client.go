package s3gcstransfer

import (
	"context"
	"fmt"
	"io"
)

// ConfigはClient初期化時の設定値をまとめた構造体です。
type Config struct {
	// GCPServiceAccountSecretNameはGoogle Cloudサービスアカウントキーを格納した
	// AWS Secrets Manager上のシークレットIDを指定します。
	GCPServiceAccountSecretName string
	// AWSRegionはデフォルトのAWSクライアントを作成する際に利用するリージョンです。
	AWSRegion string
	// SecretsManagerはシークレットを取得するためのカスタム実装を差し込む場合に設定します。
	SecretsManager SecretsManager
	// S3ClientはS3クライアントの実装を差し替えるために使用します。
	S3Client S3Client
	// GCSFactoryはGCSクライアント生成処理を差し替えるためのファクトリです。
	GCSFactory GCSFactory
}

// ClientはGCSとS3の連携処理を提供する高水準APIです。
type Client struct {
	gcs     GCSClient
	s3      S3Client
	secrets SecretsManager

	serviceAccountSecretName string
	gcsFactory               GCSFactory
}

// Newは指定されたConfigを基にClientを生成します。
func New(ctx context.Context, cfg Config) (*Client, error) {
	if cfg.GCPServiceAccountSecretName == "" {
		return nil, fmt.Errorf("GCPServiceAccountSecretName is required")
	}

	secrets := cfg.SecretsManager
	if secrets == nil {
		defaultSecrets, err := newAWSSecretsManager(ctx, cfg.AWSRegion)
		if err != nil {
			return nil, fmt.Errorf("create secrets manager: %w", err)
		}
		secrets = defaultSecrets
	}

	s3Client := cfg.S3Client
	if s3Client == nil {
		defaultS3, err := newAWSS3Client(ctx, cfg.AWSRegion)
		if err != nil {
			return nil, fmt.Errorf("create s3 client: %w", err)
		}
		s3Client = defaultS3
	}

	gcsFactory := cfg.GCSFactory
	if gcsFactory == nil {
		gcsFactory = defaultGCSFactory
	}

	credsJSON, err := secrets.GetSecretValue(ctx, cfg.GCPServiceAccountSecretName)
	if err != nil {
		return nil, fmt.Errorf("fetch gcp credentials: %w", err)
	}

	gcsClient, err := gcsFactory(ctx, []byte(credsJSON))
	if err != nil {
		return nil, fmt.Errorf("create gcs client: %w", err)
	}

	return &Client{
		gcs:                      gcsClient,
		s3:                       s3Client,
		secrets:                  secrets,
		serviceAccountSecretName: cfg.GCPServiceAccountSecretName,
		gcsFactory:               gcsFactory,
	}, nil
}

// ListGCSBucketは指定したバケットおよびプレフィックス以下のオブジェクト一覧を返します。
func (c *Client) ListGCSBucket(ctx context.Context, bucket string, prefix string) ([]ObjectInfo, error) {
	return c.gcs.ListObjects(ctx, bucket, prefix)
}

// DownloadGCSObjectはGCSからオブジェクトを取得し、指定されたWriterへ書き込みます。
func (c *Client) DownloadGCSObject(ctx context.Context, bucket string, object string, dst io.Writer) error {
	return c.gcs.DownloadObject(ctx, bucket, object, dst)
}

// TransferS3ObjectToGCSはS3上のオブジェクトをGCSへ転送します。
func (c *Client) TransferS3ObjectToGCS(ctx context.Context, s3Bucket string, s3Key string, gcsBucket string, gcsObject string) error {
	reader, err := c.s3.GetObject(ctx, s3Bucket, s3Key)
	if err != nil {
		return fmt.Errorf("download from s3: %w", err)
	}
	defer reader.Close()

	if err := c.gcs.UploadObject(ctx, gcsBucket, gcsObject, reader); err != nil {
		return fmt.Errorf("upload to gcs: %w", err)
	}

	return nil
}

// TransferGCSObjectToS3はGCS上のオブジェクトをS3へ転送します。
func (c *Client) TransferGCSObjectToS3(ctx context.Context, gcsBucket string, gcsObject string, s3Bucket string, s3Key string) error {
	reader, err := c.gcs.OpenReader(ctx, gcsBucket, gcsObject)
	if err != nil {
		return fmt.Errorf("download from gcs: %w", err)
	}
	defer reader.Close()

	if err := c.s3.PutObject(ctx, s3Bucket, s3Key, reader); err != nil {
		return fmt.Errorf("upload to s3: %w", err)
	}

	return nil
}

// Closeは内部で利用しているリソースを解放します。
func (c *Client) Close() error {
	if c.gcs == nil {
		return nil
	}
	return c.gcs.Close()
}
