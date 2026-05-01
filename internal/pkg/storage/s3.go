package storage

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

type S3Config struct {
	Endpoint        string
	PublicEndpoint  string
	Region          string
	AccessKeyID     string
	SecretAccessKey string
	Bucket          string
}

type S3Storage struct {
	client         *s3.Client       // internal endpoint — API calls (HeadObject, CreateBucket, etc.)
	presign        *s3.PresignClient // public endpoint — presigned URLs for browsers
	bucket         string
	publicEndpoint string
}

func newS3Client(awsCfg aws.Config, endpoint string) *s3.Client {
	return s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(endpoint)
		o.UsePathStyle = true
	})
}

func NewS3Storage(cfg S3Config) (*S3Storage, error) {
	awsCfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(cfg.AccessKeyID, cfg.SecretAccessKey, ""),
		),
		config.WithRegion(cfg.Region),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	publicEndpoint := cfg.PublicEndpoint
	if publicEndpoint == "" {
		publicEndpoint = cfg.Endpoint
	}

	internalClient := newS3Client(awsCfg, cfg.Endpoint)

	// Use a separate client for presigning so the signature's Host matches
	// the public endpoint that browsers will use in the PUT request.
	presignClient := internalClient
	if publicEndpoint != cfg.Endpoint {
		presignClient = newS3Client(awsCfg, publicEndpoint)
	}

	return &S3Storage{
		client:         internalClient,
		presign:        s3.NewPresignClient(presignClient),
		bucket:         cfg.Bucket,
		publicEndpoint: publicEndpoint,
	}, nil
}

// NewS3StorageWithClient builds storage from an existing client (tests where a single
// endpoint covers both internal API calls and browser-accessible presigned URLs).
func NewS3StorageWithClient(client *s3.Client, bucket, endpoint string) *S3Storage {
	return &S3Storage{
		client:         client,
		presign:        s3.NewPresignClient(client),
		bucket:         bucket,
		publicEndpoint: endpoint,
	}
}

// NewS3StorageFromClients builds storage with separate internal and presign clients.
// Use this when the internal endpoint (container-to-container) differs from the
// public endpoint (browser-to-MinIO), which is the Docker production scenario.
func NewS3StorageFromClients(internalClient, presignClient *s3.Client, bucket, _, publicEndpoint string) (*S3Storage, error) {
	return &S3Storage{
		client:         internalClient,
		presign:        s3.NewPresignClient(presignClient),
		bucket:         bucket,
		publicEndpoint: publicEndpoint,
	}, nil
}

// GenerateUploadURL creates a pre-signed PUT URL valid for browsers.
// The presign client is already configured for the public endpoint, so no
// hostname replacement is needed and the signature is valid for browser requests.
func (s *S3Storage) GenerateUploadURL(ctx context.Context, key string, expiry time.Duration) (string, error) {
	req, err := s.presign.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	}, s3.WithPresignExpires(expiry))
	if err != nil {
		return "", fmt.Errorf("failed to generate upload URL: %w", err)
	}
	return req.URL, nil
}

// GetPublicURL returns the browser-accessible URL for an object.
func (s *S3Storage) GetPublicURL(key string) string {
	return fmt.Sprintf("%s/%s/%s", s.publicEndpoint, s.bucket, key)
}

func (s *S3Storage) DeleteObject(ctx context.Context, key string) error {
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("failed to delete object: %w", err)
	}
	return nil
}

func (s *S3Storage) ObjectExists(ctx context.Context, key string) (bool, error) {
	_, err := s.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return false, nil
	}
	return true, nil
}

func (s *S3Storage) CreateBucket(ctx context.Context) error {
	_, err := s.client.CreateBucket(ctx, &s3.CreateBucketInput{
		Bucket: aws.String(s.bucket),
	})
	if err != nil {
		return nil
	}
	return nil
}

// SetPublicRead makes the bucket world-readable so <img src="..."> works in browsers.
// Idempotent — safe to call on every startup.
func (s *S3Storage) SetPublicRead(ctx context.Context) error {
	policy := fmt.Sprintf(`{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"AWS":["*"]},"Action":["s3:GetObject"],"Resource":["arn:aws:s3:::%s/*"]}]}`, s.bucket)
	_, err := s.client.PutBucketPolicy(ctx, &s3.PutBucketPolicyInput{
		Bucket: aws.String(s.bucket),
		Policy: aws.String(policy),
	})
	if err != nil {
		return fmt.Errorf("failed to set public-read bucket policy: %w", err)
	}
	return nil
}

// SetupCORS configures the bucket to allow browser PUT uploads from the given origins.
func (s *S3Storage) SetupCORS(ctx context.Context, allowedOrigins []string) error {
	_, err := s.client.PutBucketCors(ctx, &s3.PutBucketCorsInput{
		Bucket: aws.String(s.bucket),
		CORSConfiguration: &types.CORSConfiguration{
			CORSRules: []types.CORSRule{
				{
					AllowedHeaders: []string{"*"},
					AllowedMethods: []string{"GET", "PUT", "POST", "DELETE", "HEAD"},
					AllowedOrigins: allowedOrigins,
					ExposeHeaders:  []string{"ETag"},
				},
			},
		},
	})
	return err
}

// UploadObject uploads data directly from a reader (server-side upload, e.g. support attachments).
func (s *S3Storage) UploadObject(ctx context.Context, key, contentType string, body io.Reader, size int64) error {
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(s.bucket),
		Key:           aws.String(key),
		Body:          body,
		ContentType:   aws.String(contentType),
		ContentLength: aws.Int64(size),
	})
	if err != nil {
		return fmt.Errorf("failed to upload object: %w", err)
	}
	return nil
}

func (s *S3Storage) GetClient() *s3.Client {
	return s.client
}

func (s *S3Storage) GetBucket() string {
	return s.bucket
}
