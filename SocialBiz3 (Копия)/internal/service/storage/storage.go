package storage

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"

	"socialbiz3/internal/config"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/google/uuid"
)

type Storage struct {
	client        *s3.Client
	bucket        string
	publicBaseURL string
}

func NewStorage(cfg *config.Config) *Storage {
	awsCfg := aws.Config{
		Region: cfg.AwsRegion,
		Credentials: aws.NewCredentialsCache(
			credentials.NewStaticCredentialsProvider(cfg.AwsAccessKey, cfg.AwsSecretKey, ""),
		),
	}

	client := s3.NewFromConfig(awsCfg, func(o *s3.Options) {
		o.UsePathStyle = true
		o.BaseEndpoint = aws.String(cfg.AwsEndpoint)
	})

	return &Storage{
		client:        client,
		bucket:        cfg.AwsBucket,
		publicBaseURL: strings.TrimRight(cfg.AwsEndpoint, "/"),
	}
}

func (s *Storage) Upload(ctx context.Context, file multipart.File, header *multipart.FileHeader) (string, error) {
	data, err := io.ReadAll(file)
	if err != nil {
		return "", err
	}

	ext := filepath.Ext(header.Filename)
	key := "uploads/" + uuid.NewString() + ext

	contentType := header.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	_, err = s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:       aws.String(s.bucket),
		Key:          aws.String(key),
		Body:         bytes.NewReader(data),
		ContentType:  aws.String(contentType),
		CacheControl: aws.String("public, max-age=31536000"),
	})
	if err != nil {
		return "", err
	}

	return s.PublicURL(key), nil
}

func (s *Storage) PublicURL(key string) string {
	return s.publicBaseURL + "/" + s.bucket + "/" + key
}
