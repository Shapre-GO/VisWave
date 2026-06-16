package cloud

import (
	"bytes"
	"context"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"
	"viswaveru/internal/config"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/google/uuid"
)

type Storage struct {
	client        *s3.Client
	presignClient *s3.PresignClient // 🌟 Специальный клиент для генерации временных ссылок
	bucket        string            // Публичный бакет
	privateBucket string            // 🌟 Твой закрытый бакет "privatebacket"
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
		presignClient: s3.NewPresignClient(client), // 🌟 Инициализируем пресайнер
		bucket:        cfg.AwsBucket,
		privateBucket: "privatebacket", // 🌟 Жестко зашиваем имя закрытого бакета (или вынеси в cfg)
		publicBaseURL: strings.TrimRight(cfg.AwsEndpoint, "/"),
	}
}

// Upload загружает файл в ПУБЛИЧНЫЙ бакет и возвращает готовую ссылку на весь интернет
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

// UploadPrivate загружает файл в ЗАКРЫТЫЙ бакет и возвращает только КЛЮЧ для базы данных
func (s *Storage) UploadPrivate(ctx context.Context, file multipart.File, header *multipart.FileHeader) (string, error) {
	data, err := io.ReadAll(file)
	if err != nil {
		return "", err
	}

	ext := filepath.Ext(header.Filename)
	// Для личных сообщений используем отдельную папку "chats/" внутри закрытого бакета
	key := "chats/" + uuid.NewString() + ext

	contentType := header.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	_, err = s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(s.privateBucket), // 🌟 Грузим в закрытый бакет
		Key:         aws.String(key),
		Body:        bytes.NewReader(data),
		ContentType: aws.String(contentType),
		// Для приватных файлов Cache-Control не пишем, чтобы браузеры не кешировали секреты на диске юзера
	})
	if err != nil {
		return "", err
	}

	// 🌟 Важно: возвращаем только КЛЮЧ (например: "chats/uuid.png"), а не полную ссылку!
	return key, nil
}

// GetPrivateURL генерирует временную безопасную ссылку на основе сохраненного ключа
func (s *Storage) GetPrivateURL(ctx context.Context, key string, duration time.Duration) (string, error) {
	// Если ключа в базе нет, то и ссылку генерировать не нужно
	if key == "" {
		return "", nil
	}

	presignedReq, err := s.presignClient.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.privateBucket), // Ищем файл в приватном бакете
		Key:    aws.String(key),
	}, func(o *s3.PresignOptions) {
		o.Expires = duration // 🌟 Время жизни ссылки (например, 15 * time.Minute)
	})
	if err != nil {
		return "", err
	}

	return presignedReq.URL, nil
}

func (s *Storage) PublicURL(key string) string {
	return s.publicBaseURL + "/" + s.bucket + "/" + key
}
