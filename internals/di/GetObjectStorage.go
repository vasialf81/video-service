package di

import (
	"context"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"

	s3_di "video-platform/video-service/internals/di/S3"
	"video-platform/video-service/internals/repository/implementation/rustfs"
	"video-platform/video-service/internals/repository/interfaces"

	log "github.com/sirupsen/logrus"
)

func ensureBucket(ctx context.Context, client *s3.Client, bucket string) {
	_, err := client.HeadBucket(ctx, &s3.HeadBucketInput{
		Bucket: aws.String(bucket),
	})

	if err == nil {
		return
	}

	// If bucket does not exist → create it
	if strings.Contains(err.Error(), "NotFound") || strings.Contains(err.Error(), "404") {
		_, err := client.CreateBucket(ctx, &s3.CreateBucketInput{
			Bucket: aws.String(bucket),
			ACL:    types.BucketCannedACLPrivate,
		})

		if err != nil {
			log.WithError(err).Fatalf("failed to create bucket: %s", bucket)
		}

		log.WithField("bucket", bucket).Info("created S3 bucket in dev mode")
	}
}

func GetObjectStorage(ctx context.Context, isDev bool) interfaces.IObjectStorage {
	s3Client := s3_di.GetS3Client(ctx)

	if isDev {
		ensureBucket(ctx, s3Client, rustfs.VIDEO_S3_BUCKET)
		ensureBucket(ctx, s3Client, rustfs.VIDEO_THUMBNAIL_S3_BUCKET)
	}

	return &rustfs.ObjectStorage{
		S3Client: s3Client,
	}
}
