package rustfs

import (
	"context"
	"fmt"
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

// DeleteVideoObject deletes a video object from the VIDEO_S3_BUCKET
func (s *ObjectStorage) DeleteVideoObject(ctx context.Context, videoKey string) error {
	// Check if the video exists before trying to delete
	exists, err := s.DoesVideoObjectExist(ctx, videoKey)
	if err != nil {
		return err
	}
	if !exists {
		return nil // Video doesn't exist, nothing to delete
	}

	// Delete the object from the VIDEO_S3_BUCKET
	_, err = s.S3Client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(VIDEO_S3_BUCKET),
		Key:    aws.String(videoKey),
	})
	if err != nil {
		return fmt.Errorf("failed to delete video object: %w", err)
	}

	return nil
}

// DeleteVideoThumbnailObject deletes a video thumbnail object from the VIDEO_THUMBNAIL_S3_BUCKET
func (s *ObjectStorage) DeleteVideoThumbnailObject(ctx context.Context, thumbnailKey string) error {
	// Check if the thumbnail exists before trying to delete
	exists, err := s.DoesVideoThumbnailExist(ctx, thumbnailKey)
	if err != nil {
		return err
	}
	if !exists {
		return nil // Thumbnail doesn't exist, nothing to delete
	}

	// Delete the object from the VIDEO_THUMBNAIL_S3_BUCKET
	_, err = s.S3Client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(VIDEO_THUMBNAIL_S3_BUCKET),
		Key:    aws.String(thumbnailKey),
	})
	if err != nil {
		return fmt.Errorf("failed to delete video thumbnail object: %w", err)
	}

	return nil
}
