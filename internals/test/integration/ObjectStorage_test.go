package integration

import (
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"video-platform/video-service/internals/di"
	"video-platform/video-service/internals/repository/implementation/rustfs"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

func TestObjectStorage_ExistsAndNotExists(t *testing.T) {
	ctx := context.Background()

	objectStorage := di.GetObjectStorage(ctx, true).(*rustfs.ObjectStorage)
	client := objectStorage.S3Client

	videoKey := "test-video.mp4"
	thumbKey := "test-thumb.jpg"

	// -------------------------
	// Arrange: upload dummy file
	// -------------------------
	_, err := client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(rustfs.VIDEO_S3_BUCKET),
		Key:    aws.String(videoKey),
		Body:   bytes.NewReader([]byte("dummy-video-content")),
	})
	require.NoError(t, err)

	_, err = client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(rustfs.VIDEO_THUMBNAIL_S3_BUCKET),
		Key:    aws.String(thumbKey),
		Body:   bytes.NewReader([]byte("dummy-thumb-content")),
	})
	require.NoError(t, err)

	// -------------------------
	// Act + Assert: exists cases
	// -------------------------
	exists, err := objectStorage.DoesVideoObjectExist(ctx, videoKey)
	require.NoError(t, err)
	require.True(t, exists)

	exists, err = objectStorage.DoesVideoThumbnailExist(ctx, thumbKey)
	require.NoError(t, err)
	require.True(t, exists)

	// -------------------------
	// Act + Assert: non-existing cases
	// -------------------------
	exists, err = objectStorage.DoesVideoObjectExist(ctx, "non-existing-video")
	require.NoError(t, err)
	require.False(t, exists)

	exists, err = objectStorage.DoesVideoThumbnailExist(ctx, "non-existing-thumb")
	require.NoError(t, err)
	require.False(t, exists)

	t.Cleanup(func() {
		_, err := client.DeleteObject(ctx, &s3.DeleteObjectInput{
			Bucket: aws.String(rustfs.VIDEO_S3_BUCKET),
			Key:    aws.String(videoKey),
		})
		require.NoError(t, err)

		_, err = client.DeleteObject(ctx, &s3.DeleteObjectInput{
			Bucket: aws.String(rustfs.VIDEO_THUMBNAIL_S3_BUCKET),
			Key:    aws.String(thumbKey),
		})
		require.NoError(t, err)
	})
}
