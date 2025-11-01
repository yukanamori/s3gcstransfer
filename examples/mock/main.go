package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	s3gcstransfer "github.com/yukanamori/s3gcstransfer"
)

func main() {
	ctx := context.Background()

	mockObjects := []s3gcstransfer.ObjectInfo{
		{
			Name:        "folder/object.txt",
			Size:        42,
			Updated:     time.Now(),
			ContentType: "text/plain",
		},
	}

	mockGCS := &s3gcstransfer.MockGCSClient{
		ListObjectsFn: func(ctx context.Context, bucket string, prefix string) ([]s3gcstransfer.ObjectInfo, error) {
			fmt.Printf("[mock] list bucket=%s prefix=%s\n", bucket, prefix)
			return mockObjects, nil
		},
		DownloadObjectFn: func(ctx context.Context, bucket string, object string, dst io.Writer) error {
			fmt.Printf("[mock] download gs://%s/%s\n", bucket, object)
			_, err := io.WriteString(dst, "mocked gcs payload")
			return err
		},
		UploadObjectFn: func(ctx context.Context, bucket string, object string, src io.Reader) error {
			fmt.Printf("[mock] upload gs://%s/%s\n", bucket, object)
			data, _ := io.ReadAll(src)
			fmt.Printf("[mock] received payload: %q\n", string(data))
			return nil
		},
		OpenReaderFn: func(ctx context.Context, bucket string, object string) (io.ReadCloser, error) {
			fmt.Printf("[mock] open reader gs://%s/%s\n", bucket, object)
			return io.NopCloser(strings.NewReader("mocked gcs payload")), nil
		},
	}

	mockS3 := &s3gcstransfer.MockS3Client{
		GetObjectFn: func(ctx context.Context, bucket string, key string) (io.ReadCloser, error) {
			fmt.Printf("[mock] get s3://%s/%s\n", bucket, key)
			return io.NopCloser(strings.NewReader("example file from s3")), nil
		},
		PutObjectFn: func(ctx context.Context, bucket string, key string, body io.Reader) error {
			fmt.Printf("[mock] put s3://%s/%s\n", bucket, key)
			data, _ := io.ReadAll(body)
			fmt.Printf("[mock] uploaded payload: %q\n", string(data))
			return nil
		},
	}

	client, err := s3gcstransfer.New(ctx, s3gcstransfer.Config{
		GCPServiceAccountSecretName: "local/mock/secret",
		SecretsManager: &s3gcstransfer.MockSecretsManager{
			Secret: `{}`,
		},
		S3Client: mockS3,
		GCSFactory: func(ctx context.Context, credentialsJSON []byte) (s3gcstransfer.GCSClient, error) {
			fmt.Printf("[mock] received credentials JSON: %q\n", string(credentialsJSON))
			return mockGCS, nil
		},
	})
	if err != nil {
		panic(err)
	}
	defer client.Close()

	if err := client.TransferS3ObjectToGCS(ctx, "local-bucket", "path/to/file.txt", "local-gcs", "folder/file.txt"); err != nil {
		panic(err)
	}

	objects, err := client.ListGCSBucket(ctx, "local-gcs", "")
	if err != nil {
		panic(err)
	}
	fmt.Println("[mock] listed objects:", objects)

	var downloaded bytes.Buffer
	if err := client.DownloadGCSObject(ctx, "local-gcs", "folder/object.txt", &downloaded); err != nil {
		panic(err)
	}
	fmt.Println("[mock] downloaded data:", downloaded.String())

	if err := client.TransferGCSObjectToS3(ctx, "local-gcs", "folder/object.txt", "local-bucket", "copied/from/gcs.txt"); err != nil {
		panic(err)
	}
}
