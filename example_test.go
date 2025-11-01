package s3gcstransfer_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	s3gcstransfer "github.com/yukanamori/s3gcstransfer"
)

func ExampleClient_roundTrip() {
	ctx := context.Background()

	mockObjects := []s3gcstransfer.ObjectInfo{
		{
			Name:        "folder/object.txt",
			Size:        42,
			Updated:     time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			ContentType: "text/plain",
		},
	}

	var s3Storage bytes.Buffer
	var gcsUploads []string

	mockGCS := &s3gcstransfer.MockGCSClient{
		ListObjectsFn: func(ctx context.Context, bucket string, prefix string) ([]s3gcstransfer.ObjectInfo, error) {
			return mockObjects, nil
		},
		OpenReaderFn: func(ctx context.Context, bucket string, object string) (io.ReadCloser, error) {
			return io.NopCloser(strings.NewReader("payload from gcs")), nil
		},
		UploadObjectFn: func(ctx context.Context, bucket string, object string, src io.Reader) error {
			data, err := io.ReadAll(src)
			if err != nil {
				return err
			}
			gcsUploads = append(gcsUploads, fmt.Sprintf("%s:%s:%s", bucket, object, string(data)))
			return nil
		},
	}

	mockS3 := &s3gcstransfer.MockS3Client{
		GetObjectFn: func(ctx context.Context, bucket string, key string) (io.ReadCloser, error) {
			return io.NopCloser(bytes.NewReader(s3Storage.Bytes())), nil
		},
		PutObjectFn: func(ctx context.Context, bucket string, key string, body io.Reader) error {
			s3Storage.Reset()
			if _, err := io.Copy(&s3Storage, body); err != nil {
				return err
			}
			return nil
		},
	}

	client, err := s3gcstransfer.New(ctx, s3gcstransfer.Config{
		GCPServiceAccountSecretName: "example/secret",
		SecretsManager: &s3gcstransfer.MockSecretsManager{
			Secret: `{}`,
		},
		S3Client: mockS3,
		GCSFactory: func(ctx context.Context, credentialsJSON []byte) (s3gcstransfer.GCSClient, error) {
			return mockGCS, nil
		},
	})
	if err != nil {
		panic(err)
	}
	defer client.Close()

	objects, err := client.ListGCSBucket(ctx, "example-gcs", "")
	if err != nil {
		panic(err)
	}

	if err := client.TransferGCSObjectToS3(ctx, "example-gcs", objects[0].Name, "example-s3", "mirror/object.txt"); err != nil {
		panic(err)
	}
	if err := client.TransferS3ObjectToGCS(ctx, "example-gcs", objects[0].Name, "example-gcs", "round-trip/object.txt"); err != nil {
		panic(err)
	}

	fmt.Println("listed:", objects[0].Name)
	fmt.Println("s3 stored:", s3Storage.String())
	fmt.Println("gcs upload:", gcsUploads[0])

	// Output:
	// listed: folder/object.txt
	// s3 stored: payload from gcs
	// gcs upload: example-gcs:round-trip/object.txt:payload from gcs
}
