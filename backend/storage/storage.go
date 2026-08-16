package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"net/url"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// Storage defines the interface for file operations.
type Storage interface {
	Upload(ctx context.Context, key string, body io.Reader) (string, error)
	GetPresignedURL(ctx context.Context, key string, expires time.Duration) (string, error)
	Delete(ctx context.Context, key string) error
}

// S3Storage implements the Storage interface for S3-compatible backends.
type S3Storage struct {
	s3Client   *s3.Client
	presignCli *s3.PresignClient
	bucket     string
	publicURL  string
}

// GlobalStorage is the global instance of Storage.
var GlobalStorage Storage

// InitStorage initializes the storage backend based on environment variables.
func InitStorage() error {
	provider := os.Getenv("STORAGE_PROVIDER")
	if provider == "" {
		provider = "local" // fallback or default
	}

	if provider != "s3" {
		return fmt.Errorf("unsupported storage provider: %s (only 's3' is implemented for now)", provider)
	}

	endpoint := os.Getenv("STORAGE_S3_ENDPOINT")
	region := os.Getenv("STORAGE_S3_REGION")
	if region == "" {
		region = "auto"
	}
	bucket := os.Getenv("STORAGE_S3_BUCKET")
	accessKey := os.Getenv("STORAGE_S3_ACCESS_KEY_ID")
	secretKey := os.Getenv("STORAGE_S3_SECRET_ACCESS_KEY")
	publicURL := os.Getenv("STORAGE_S3_PUBLIC_URL")
	forcePathStyle := os.Getenv("STORAGE_S3_FORCE_PATH_STYLE") == "true"

	if bucket == "" || accessKey == "" || secretKey == "" {
		return fmt.Errorf("missing S3 configuration variables: bucket, access key or secret key")
	}

	var optFns []func(*config.LoadOptions) error
	optFns = append(optFns, config.WithRegion(region))
	optFns = append(optFns, config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(accessKey, secretKey, "")))

	cfg, err := config.LoadDefaultConfig(context.TODO(), optFns...)
	if err != nil {
		return fmt.Errorf("failed to load S3 config: %w", err)
	}

	s3Client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		if endpoint != "" {
			o.BaseEndpoint = aws.String(endpoint)
		}
		o.UsePathStyle = forcePathStyle
	})

	presignClient := s3Client
	if publicURL != "" {
		presignClient = s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(publicURL)
			o.UsePathStyle = forcePathStyle
		})
	}
	presignCli := s3.NewPresignClient(presignClient)

	// Ensure the bucket exists (useful for local MinIO setups)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err = s3Client.HeadBucket(ctx, &s3.HeadBucketInput{
		Bucket: aws.String(bucket),
	})
	if err != nil {
		log.Printf("Bucket %s not found or inaccessible, attempting to create it...", bucket)
		_, err = s3Client.CreateBucket(ctx, &s3.CreateBucketInput{
			Bucket: aws.String(bucket),
		})
		if err != nil {
			log.Printf("Warning: failed to create bucket %s: %v", bucket, err)
		} else {
			log.Printf("Bucket %s created successfully", bucket)
		}
	}

	GlobalStorage = &S3Storage{
		s3Client:   s3Client,
		presignCli: presignCli,
		bucket:     bucket,
		publicURL:  publicURL,
	}

	log.Printf("S3 Storage initialized successfully (Bucket: %s, Endpoint: %s)", bucket, endpoint)
	return nil
}

// Upload uploads a reader stream to the S3 bucket.
func (s *S3Storage) Upload(ctx context.Context, key string, body io.Reader) (string, error) {
	// Read entire body to bytes to determine Content-Length and allow seeking (required by S3 client)
	data, err := io.ReadAll(body)
	if err != nil {
		return "", fmt.Errorf("failed to read upload body: %w", err)
	}

	_, err = s.s3Client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(s.bucket),
		Key:           aws.String(key),
		Body:          bytes.NewReader(data),
		ContentLength: aws.Int64(int64(len(data))),
	})
	if err != nil {
		return "", fmt.Errorf("failed to upload object to S3: %w", err)
	}

	return key, nil
}

// GetPresignedURL generates a temporary presigned URL for downloading/viewing a file.
func (s *S3Storage) GetPresignedURL(ctx context.Context, key string, expires time.Duration) (string, error) {
	req, err := s.presignCli.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	}, func(o *s3.PresignOptions) {
		o.Expires = expires
	})
	if err != nil {
		return "", fmt.Errorf("failed to generate presigned URL: %w", err)
	}

	urlStr := req.URL

	// If a public URL base is defined, replace the endpoint prefix in the URL.
	// This solves localhost vs. minio Docker container name mismatch.
	if s.publicURL != "" {
		urlStr = s.replaceURLHost(urlStr)
	}

	return urlStr, nil
}

// Delete removes an object from the S3 bucket.
func (s *S3Storage) Delete(ctx context.Context, key string) error {
	_, err := s.s3Client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("failed to delete object from S3: %w", err)
	}
	return nil
}

// replaceURLHost rewrites the URL scheme and host using storage_s3_public_url.
func (s *S3Storage) replaceURLHost(urlStr string) string {
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return urlStr
	}

	parsedPub, err := url.Parse(s.publicURL)
	if err != nil {
		return urlStr
	}

	parsedURL.Scheme = parsedPub.Scheme
	parsedURL.Host = parsedPub.Host

	return parsedURL.String()
}
