package di

import (
	"context"
	"os"

	log "github.com/sirupsen/logrus"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

var S3Client *s3.Client

func GetS3Client(ctx context.Context) *s3.Client {
	if S3Client != nil {
		return S3Client
	}

	accessKey := os.Getenv("S3_ACCESS_KEY")
	if accessKey == "" {
		log.WithField("env", "S3_ACCESS_KEY").Fatal("missing required environment variable")
	}

	secretKey := os.Getenv("S3_SECRET_KEY")
	if secretKey == "" {
		log.WithField("env", "S3_SECRET_KEY").Fatal("missing required environment variable")
	}

	region := os.Getenv("S3_REGION")
	if region == "" {
		log.WithField("env", "S3_REGION").Fatal("missing required environment variable")
	}

	// it's used rustfs thus, another s3 url is used
	endpoint := os.Getenv("S3_URL")
	if endpoint == "" {
		log.WithField("env", "S3_URL").Fatal("missing required environment variable")
	}

	cfg := aws.Config{
		Region: region,
		Credentials: aws.NewCredentialsCache(
			credentials.NewStaticCredentialsProvider(accessKey, secretKey, ""),
		),
	}

	S3Client = s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(endpoint)
		o.UsePathStyle = true
	})

	log.WithFields(log.Fields{
		"region":   region,
		"endpoint": endpoint,
	}).Info("RustFS S3 client initialized")

	return S3Client
}
