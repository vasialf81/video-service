package rustfs

import (
	"context"
	"strings"

	s3_di "video-platform/video-service/internals/di/S3"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type ObjectStorage struct {
	S3Client *s3.Client
}

const VIDEO_S3_BUCKET = "video"
const VIDEO_THUMBNAIL_S3_BUCKET = "video-thumbnail"

// DoesObjectExist checks if an object exists in a given bucket
func (s *ObjectStorage) DoesObjectExist(ctx context.Context, bucketName, objectRef string) (bool, error) {
	if s.S3Client == nil {
		return false, nil
	}

	_, err := s.S3Client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(bucketName),
		Key:    aws.String(objectRef),
	})

	if err != nil {
		// on connection error, recreate client
		if !strings.Contains("NotFound", err.Error()) {
			client := s3_di.GetS3Client(ctx)
			s.S3Client = client
		}
		
		// In S3, missing object also returns error (commonly 404/NotFound)
		return false, nil
	}

	return true, nil
}

// DoesVideoObjectExist checks if a video file exists in VIDEO_S3_BUCKET
func (s *ObjectStorage) DoesVideoObjectExist(ctx context.Context, videoRef string) (bool, error) {
	return s.DoesObjectExist(ctx, VIDEO_S3_BUCKET, videoRef)
}

// DoesVideoThumbnailExist checks if a thumbnail exists in VIDEO_THUMBNAIL_S3_BUCKET
func (s *ObjectStorage) DoesVideoThumbnailExist(ctx context.Context, thumbnailRef string) (bool, error) {
	return s.DoesObjectExist(ctx, VIDEO_THUMBNAIL_S3_BUCKET, thumbnailRef)
}
