package migration

import (
	"context"
	"errors"
	"fmt"
	"moodo/internal/config"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

// CreateBuckets ensures the configured S3/MinIO bucket exists and sets
// public anonymous read access — equivalent to:
//
//	mc mb --ignore-existing local/<bucket>
//	mc anonymous set public local/<bucket>
//
// Idempotent — safe to call on every startup.
func CreateBuckets(
	ctx context.Context,
	cfg config.S3Config,
	client *s3.Client,
) error {
	bucket := cfg.Bucket

	// 1. Create bucket if not exists (mc mb --ignore-existing)
	_, err := client.HeadBucket(ctx, &s3.HeadBucketInput{
		Bucket: aws.String(bucket),
	})

	if err != nil {
		var notFound *types.NotFound
		if !errors.As(err, &notFound) {
			// MinIO sometimes returns generic errors — try creating anyway
		}

		_, err = client.CreateBucket(ctx, &s3.CreateBucketInput{
			Bucket: aws.String(bucket),
		})
		if err != nil {
			return fmt.Errorf("create bucket %q: %w", bucket, err)
		}
	}

	// 2. Set public anonymous read (mc anonymous set public)
	policy := fmt.Sprintf(`{
		"Version":"2012-10-17",
		"Statement":[{
			"Effect":"Allow",
			"Principal":{"AWS":["*"]},
			"Action":["s3:GetBucketLocation","s3:ListBucket"],
			"Resource":["arn:aws:s3:::%s"]
		},{
			"Effect":"Allow",
			"Principal":{"AWS":["*"]},
			"Action":["s3:GetObject"],
			"Resource":["arn:aws:s3:::%s/*"]
		}]
	}`, bucket, bucket)

	_, err = client.PutBucketPolicy(ctx, &s3.PutBucketPolicyInput{
		Bucket: aws.String(bucket),
		Policy: aws.String(policy),
	})
	if err != nil {
		return fmt.Errorf("set public policy on %q: %w", bucket, err)
	}

	return nil
}
