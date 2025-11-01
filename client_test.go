package s3gcstransfer

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewUsesProvidedDependencies(t *testing.T) {
	ctx := context.Background()
	mockGCS := &MockGCSClient{}
	mockS3 := &MockS3Client{}
	mockSecrets := &MockSecretsManager{Secret: `{"mock":"cred"}`}

	var receivedCreds []byte
	var factoryCalls int

	client, err := New(ctx, Config{
		GCPServiceAccountSecretName: "secret/id",
		SecretsManager:              mockSecrets,
		S3Client:                    mockS3,
		GCSFactory: func(ctx context.Context, credentialsJSON []byte) (GCSClient, error) {
			factoryCalls++
			receivedCreds = append([]byte(nil), credentialsJSON...)
			return mockGCS, nil
		},
	})

	require.NoError(t, err)
	require.Equal(t, 1, factoryCalls)
	require.Equal(t, mockGCS, client.gcs)
	require.Equal(t, mockS3, client.s3)
	require.Equal(t, `{"mock":"cred"}`, string(receivedCreds))
}

func TestNewRequiresSecretName(t *testing.T) {
	ctx := context.Background()
	_, err := New(ctx, Config{})
	require.Error(t, err)
}

func TestNewPropagatesSecretErrors(t *testing.T) {
	ctx := context.Background()
	mockSecrets := &MockSecretsManager{Err: errors.New("boom")}

	_, err := New(ctx, Config{
		GCPServiceAccountSecretName: "secret/id",
		SecretsManager:              mockSecrets,
		S3Client:                    &MockS3Client{},
		GCSFactory: func(ctx context.Context, credentialsJSON []byte) (GCSClient, error) {
			return &MockGCSClient{}, nil
		},
	})

	require.Error(t, err)
	require.Contains(t, err.Error(), "boom")
}

func TestTransferS3ObjectToGCS(t *testing.T) {
	ctx := context.Background()

	var uploaded []byte
	mockGCS := &MockGCSClient{
		UploadObjectFn: func(ctx context.Context, bucket string, object string, src io.Reader) error {
			data, err := io.ReadAll(src)
			if err != nil {
				return err
			}
			uploaded = append([]byte(nil), data...)
			require.Equal(t, "gcs-bucket", bucket)
			require.Equal(t, "dest/object.txt", object)
			return nil
		},
	}

	mockS3 := &MockS3Client{
		GetObjectFn: func(ctx context.Context, bucket string, key string) (io.ReadCloser, error) {
			require.Equal(t, "s3-bucket", bucket)
			require.Equal(t, "source/object.txt", key)
			return io.NopCloser(strings.NewReader("test payload")), nil
		},
	}

	client := &Client{
		gcs: mockGCS,
		s3:  mockS3,
	}

	err := client.TransferS3ObjectToGCS(ctx, "s3-bucket", "source/object.txt", "gcs-bucket", "dest/object.txt")
	require.NoError(t, err)
	require.Equal(t, "test payload", string(uploaded))
}

func TestTransferGCSObjectToS3(t *testing.T) {
	ctx := context.Background()

	mockGCS := &MockGCSClient{
		OpenReaderFn: func(ctx context.Context, bucket string, object string) (io.ReadCloser, error) {
			require.Equal(t, "gcs-bucket", bucket)
			require.Equal(t, "object.txt", object)
			return io.NopCloser(strings.NewReader("gcs payload")), nil
		},
	}

	var uploaded []byte
	mockS3 := &MockS3Client{
		PutObjectFn: func(ctx context.Context, bucket string, key string, body io.Reader) error {
			require.Equal(t, "s3-bucket", bucket)
			require.Equal(t, "dest/object.txt", key)
			data, err := io.ReadAll(body)
			if err != nil {
				return err
			}
			uploaded = append([]byte(nil), data...)
			return nil
		},
	}

	client := &Client{
		gcs: mockGCS,
		s3:  mockS3,
	}

	err := client.TransferGCSObjectToS3(ctx, "gcs-bucket", "object.txt", "s3-bucket", "dest/object.txt")
	require.NoError(t, err)
	require.Equal(t, "gcs payload", string(uploaded))
}

func TestListGCSBucket(t *testing.T) {
	ctx := context.Background()
	expected := []ObjectInfo{
		{Name: "a", Size: 1},
		{Name: "b", Size: 2},
	}

	mockGCS := &MockGCSClient{
		ListObjectsFn: func(ctx context.Context, bucket string, prefix string) ([]ObjectInfo, error) {
			require.Equal(t, "bucket", bucket)
			require.Equal(t, "prefix/", prefix)
			return expected, nil
		},
	}

	client := &Client{
		gcs: mockGCS,
	}

	actual, err := client.ListGCSBucket(ctx, "bucket", "prefix/")
	require.NoError(t, err)
	require.Equal(t, expected, actual)
}

func TestDownloadGCSObject(t *testing.T) {
	ctx := context.Background()

	mockGCS := &MockGCSClient{
		DownloadObjectFn: func(ctx context.Context, bucket string, object string, dst io.Writer) error {
			require.Equal(t, "bucket", bucket)
			require.Equal(t, "object.txt", object)
			_, err := dst.Write([]byte("content"))
			return err
		},
	}

	client := &Client{
		gcs: mockGCS,
	}

	var buf bytes.Buffer
	err := client.DownloadGCSObject(ctx, "bucket", "object.txt", &buf)
	require.NoError(t, err)
	require.Equal(t, "content", buf.String())
}
