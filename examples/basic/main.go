package main

import (
	"context"
	"fmt"
	"log"
	"path"
	"time"

	s3gcstransfer "github.com/yukanamori/s3gcstransfer"
)

const (
	secretName      = "your/secret/id"
	awsRegion       = "ap-northeast-1"
	gcsBucket       = "your-gcs-bucket"
	gcsPrefix       = ""
	s3Bucket        = "your-s3-bucket"
	s3KeyPrefix     = "gcs-mirror"
	roundTripPrefix = "round-trip"
)

func main() {
	ctx := context.Background()

	if secretName == "" || gcsBucket == "" || s3Bucket == "" {
		log.Fatal("please update the constants in examples/basic/main.go with real resource names")
	}

	client, err := s3gcstransfer.New(ctx, s3gcstransfer.Config{
		GCPServiceAccountSecretName: secretName,
		AWSRegion:                   awsRegion,
	})
	if err != nil {
		log.Fatalf("failed to initialize transfer client: %v", err)
	}
	defer client.Close()

	objects, err := client.ListGCSBucket(ctx, gcsBucket, gcsPrefix)
	if err != nil {
		log.Fatalf("list gcs objects: %v", err)
	}
	if len(objects) == 0 {
		log.Fatalf("no objects found in gs://%s/%s", gcsBucket, gcsPrefix)
	}

	target := objects[0]
	fmt.Printf("found object: gs://%s/%s (size=%d updated=%s)\n",
		gcsBucket, target.Name, target.Size, target.Updated.Format(time.RFC3339))

	s3Key := path.Join(s3KeyPrefix, path.Base(target.Name))
	if err := client.TransferGCSObjectToS3(ctx, gcsBucket, target.Name, s3Bucket, s3Key); err != nil {
		log.Fatalf("transfer gcs -> s3: %v", err)
	}
	fmt.Printf("copied gs://%s/%s to s3://%s/%s\n", gcsBucket, target.Name, s3Bucket, s3Key)

	dstObject := path.Join(roundTripPrefix, path.Base(target.Name))
	if err := client.TransferS3ObjectToGCS(ctx, s3Bucket, s3Key, gcsBucket, dstObject); err != nil {
		log.Fatalf("transfer s3 -> gcs: %v", err)
	}
	fmt.Printf("copied back s3://%s/%s to gs://%s/%s\n", s3Bucket, s3Key, gcsBucket, dstObject)
}
