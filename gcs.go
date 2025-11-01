package s3gcstransfer

import (
	"context"
	"fmt"
	"io"

	"cloud.google.com/go/storage"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
)

type googleGCSClient struct {
	client *storage.Client
}

func defaultGCSFactory(ctx context.Context, credentialsJSON []byte) (GCSClient, error) {
	client, err := storage.NewClient(ctx, option.WithCredentialsJSON(credentialsJSON))
	if err != nil {
		return nil, fmt.Errorf("create storage client: %w", err)
	}
	return &googleGCSClient{
		client: client,
	}, nil
}

func (g *googleGCSClient) ListObjects(ctx context.Context, bucket string, prefix string) ([]ObjectInfo, error) {
	it := g.client.Bucket(bucket).Objects(ctx, &storage.Query{
		Prefix: prefix,
	})

	var objects []ObjectInfo
	for {
		attr, err := it.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("list objects in bucket %q: %w", bucket, err)
		}

		metadataCopy := make(map[string]string, len(attr.Metadata))
		for k, v := range attr.Metadata {
			metadataCopy[k] = v
		}

		objects = append(objects, ObjectInfo{
			Name:        attr.Name,
			Size:        attr.Size,
			Updated:     attr.Updated,
			ContentType: attr.ContentType,
			ETag:        attr.Etag,
			Metadata:    metadataCopy,
		})
	}

	return objects, nil
}

func (g *googleGCSClient) DownloadObject(ctx context.Context, bucket string, object string, dst io.Writer) error {
	reader, err := g.OpenReader(ctx, bucket, object)
	if err != nil {
		return err
	}
	defer reader.Close()

	if _, err := io.Copy(dst, reader); err != nil {
		return fmt.Errorf("read gcs object gs://%s/%s: %w", bucket, object, err)
	}

	return nil
}

func (g *googleGCSClient) UploadObject(ctx context.Context, bucket string, object string, src io.Reader) error {
	writer := g.client.Bucket(bucket).Object(object).NewWriter(ctx)
	if _, err := io.Copy(writer, src); err != nil {
		if closeErr := writer.Close(); closeErr != nil {
			return fmt.Errorf("write gcs object gs://%s/%s: %v (close error: %w)", bucket, object, err, closeErr)
		}
		return fmt.Errorf("write gcs object gs://%s/%s: %w", bucket, object, err)
	}

	if err := writer.Close(); err != nil {
		return fmt.Errorf("close gcs writer gs://%s/%s: %w", bucket, object, err)
	}

	return nil
}

// Closeは内部のGCSクライアントを解放します。
func (g *googleGCSClient) Close() error {
	return g.client.Close()
}

// OpenReaderはGCSオブジェクトの読み取り用Readerを返します。
func (g *googleGCSClient) OpenReader(ctx context.Context, bucket string, object string) (io.ReadCloser, error) {
	reader, err := g.client.Bucket(bucket).Object(object).NewReader(ctx)
	if err != nil {
		return nil, fmt.Errorf("open gcs object gs://%s/%s for reading: %w", bucket, object, err)
	}
	return reader, nil
}
