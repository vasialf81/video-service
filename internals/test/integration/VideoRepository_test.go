package integration

import (
	"context"
	"testing"
	"time"
	"video-platform/video-service/internals/di"
	"video-platform/video-service/internals/entity"

	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestGetUserVideos_ShouldReturnErrorForNonExistingUser(t *testing.T) {
	// Setup context and DI to get the MongoDB client and VideoRepository
	ctx := context.Background()
	videoRepo := di.GetVideoRepository(ctx)

	// Test with a non-existing user (invalid userID)
	authorUserID := "author-123" // Assuming this is a valid author ID
	searchPhrase := "sample"
	sortOption := entity.LATEST
	videoCount := 5
	offset := 0

	// Call GetUserVideos with a non-existing user
	videos, err := videoRepo.GetUserVideos(ctx, authorUserID, searchPhrase, sortOption, videoCount, offset, false)

	// Assert the error should be nil, but no videos should be returned
	require.Error(t, err)
	require.Len(t, videos, 0) // No videos should be returned for a non-existing user
}

func TestGetUserVideos_ShouldReturnInsertedVideos(t *testing.T) {
	// Setup context and DI to get the MongoDB client and VideoRepository
	ctx := context.Background()
	videoRepo := di.GetVideoRepository(ctx)
	db_connection := di.GetMongodbClient(ctx)

	title := "example video"
	authorID := bson.NewObjectID().Hex()
	// Insert a test video document into the MongoDB collection
	video := entity.PreviewUserVideo{
		Titles: map[int]string{
			int(entity.ENGLISH): title,
		},
		ThumbnailSrc:     "test-thumbnail.jpg",
		CreatedTimestamp: int(time.Now().Unix()),
		Views:            100,
		VisibilityType:   entity.VideoPublic,
		VideoHash:        "sample-video-hash",
		AuthorID:         authorID,
		Duration:         1000,
	}

	// Insert the video document directly into the database
	collection := db_connection.Collection("Video")
	_, err := collection.InsertOne(ctx, bson.M{
		"author_id":         authorID,
		"timestamp":         video.CreatedTimestamp,
		"titles":            bson.M{"en": title},
		"views_count":       video.Views,
		"visibility_type":   video.VisibilityType,
		"hash":              video.VideoHash,
		"preview_image_ref": video.ThumbnailSrc,
		"duration":          video.Duration,
	})
	require.NoError(t, err)

	// Now, call GetUserVideos with valid parameters
	videos, err := videoRepo.GetUserVideos(ctx, authorID, "", entity.POPULAR, 5, 0, authorID == "user-123")

	// Assert no error and at least one video is returned
	require.NoError(t, err)
	require.NotNil(t, videos)
	require.Len(t, videos, 1) // We inserted 1 video, so we expect 1 result

	captured_video := videos[0]
	// Optionally, assert the returned video matches the inserted video
	require.Equal(t, video, captured_video)

	// Clean up by deleting the video document after the test
	_, err = collection.DeleteMany(ctx, bson.M{"hash": video.VideoHash})
	require.NoError(t, err)
}
