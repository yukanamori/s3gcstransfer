package s3gcstransfer

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
)

type awsSecretsManager struct {
	client *secretsmanager.Client
}

func newAWSSecretsManager(ctx context.Context, region string) (SecretsManager, error) {
	opts := []func(*config.LoadOptions) error{}
	if region != "" {
		opts = append(opts, config.WithRegion(region))
	}

	cfg, err := config.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("load aws config: %w", err)
	}

	return &awsSecretsManager{
		client: secretsmanager.NewFromConfig(cfg),
	}, nil
}

func (a *awsSecretsManager) GetSecretValue(ctx context.Context, secretID string) (string, error) {
	out, err := a.client.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
		SecretId: aws.String(secretID),
	})
	if err != nil {
		return "", fmt.Errorf("get secret %q: %w", secretID, err)
	}

	if out.SecretString != nil {
		return *out.SecretString, nil
	}

	if len(out.SecretBinary) > 0 {
		data := make([]byte, base64.StdEncoding.DecodedLen(len(out.SecretBinary)))
		n, err := base64.StdEncoding.Decode(data, out.SecretBinary)
		if err != nil {
			return "", fmt.Errorf("decode binary secret: %w", err)
		}
		return string(data[:n]), nil
	}

	return "", fmt.Errorf("secret %q has no payload", secretID)
}

type awsS3Client struct {
	client *s3.Client
}

func newAWSS3Client(ctx context.Context, region string) (S3Client, error) {
	opts := []func(*config.LoadOptions) error{}
	if region != "" {
		opts = append(opts, config.WithRegion(region))
	}

	cfg, err := config.LoadDefaultConfig(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("load aws config: %w", err)
	}

	return &awsS3Client{
		client: s3.NewFromConfig(cfg),
	}, nil
}

func (a *awsS3Client) GetObject(ctx context.Context, bucket string, key string) (io.ReadCloser, error) {
	out, err := a.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, fmt.Errorf("get object s3://%s/%s: %w", bucket, key, err)
	}
	return out.Body, nil
}

func (a *awsS3Client) PutObject(ctx context.Context, bucket string, key string, body io.Reader) error {
	_, err := a.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
		Body:   body,
	})
	if err != nil {
		return fmt.Errorf("put object s3://%s/%s: %w", bucket, key, err)
	}
	return nil
}
