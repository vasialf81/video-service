package unit

import (
	"context"
	"strings"
	"testing"
	"time"

	"video-platform/video-service/internals/entity"
	"video-platform/video-service/internals/service/implementation"

	"github.com/stretchr/testify/require"
)

// ======================================================
// MOCKS
// ======================================================

// --------------------
// ObjectStorage mock
// --------------------
type MockObjectStorage struct {
	VideoExists     bool
	ThumbnailExists bool
}

// DeleteVideoObject deletes a video object from the VIDEO_S3_BUCKET
func (s *MockObjectStorage) DeleteVideoObject(ctx context.Context, videoKey string) error {
	return nil
}

// DeleteVideoThumbnailObject deletes a video thumbnail object from the VIDEO_THUMBNAIL_S3_BUCKET
func (s *MockObjectStorage) DeleteVideoThumbnailObject(ctx context.Context, thumbnailKey string) error {

	return nil
}

func (m *MockObjectStorage) DoesObjectExist(ctx context.Context, bucketName, objectRef string) (bool, error) {
	return true, nil
}

func (m *MockObjectStorage) DoesVideoObjectExist(ctx context.Context, videoRef string) (bool, error) {
	return m.VideoExists, nil
}

func (m *MockObjectStorage) DoesVideoThumbnailExist(ctx context.Context, thumbnailRef string) (bool, error) {
	return m.ThumbnailExists, nil
}

// --------------------
// Queue mock
// --------------------
type MockVideoProcessingQueue struct {
	Called bool
	Input  entity.CreateVideo
	Err    error
}

func (m *MockVideoProcessingQueue) PushVideo(ctx context.Context, email string, v entity.CreateVideo) error {
	m.Called = true
	m.Input = v
	return m.Err
}

// ======================================================
// HELPERS
// ======================================================

func longString(n int) string {
	return strings.Repeat("a", n)
}

// MockUserRepository implements IUserRepository for testing purposes
type MockUserRepository struct{}

// GetUserEmail always returns a dummy email
func (m *MockUserRepository) GetUserEmail(ctx context.Context, userID string) (string, error) {
	return "dummy@example.com", nil
}

func (m *MockUserRepository) GetUserType(context context.Context, userID string) (entity.UserType, error) {
	return entity.AuthorizedUser, nil
}

func (m *MockUserRepository) DecreaseUserVideoCount(ctx context.Context, userID string) error {
	return nil
}

func newService(os *MockObjectStorage, q *MockVideoProcessingQueue) *implementation.VideoService {
	return &implementation.VideoService{
		ObjectStorage:        os,
		VideoProcessingQueue: q,
		UserRepository:       &MockUserRepository{},
	}
}

// ======================================================
// TEST 1 — invalid title/description
// ======================================================

func TestCreateVideo_InvalidTitleAndDescription(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name  string
		video entity.CreateVideo
	}{
		{
			name: "title too short",
			video: entity.CreateVideo{
				AuthorID:    "a1",
				Title:       "short",
				Description: "valid description",
			},
		},
		{
			name: "title too long",
			video: entity.CreateVideo{
				AuthorID:    "a1",
				Title:       longString(101),
				Description: "valid description",
			},
		},
		{
			name: "description too long",
			video: entity.CreateVideo{
				AuthorID:    "a1",
				Title:       "valid title 123",
				Description: longString(301),
			},
		},
		{
			name: "invalid symbol in title",
			video: entity.CreateVideo{
				AuthorID:    "a1",
				Title:       "invalid!title",
				Description: "valid description",
			},
		},
		{
			name: "non-ascii title",
			video: entity.CreateVideo{
				AuthorID:    "a1",
				Title:       "валидный title",
				Description: "valid description",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			queue := &MockVideoProcessingQueue{}
			os := &MockObjectStorage{
				VideoExists:     true,
				ThumbnailExists: true,
			}

			service := newService(os, queue)

			ok, err := service.CreateVideo(ctx, tt.video)

			require.Error(t, err)
			require.False(t, ok)
			require.False(t, queue.Called)
		})
	}
}

// ======================================================
// TEST 2 — invalid refs (S3 missing objects)
// ======================================================

func TestCreateVideo_InvalidRefs_MissingS3(t *testing.T) {
	ctx := context.Background()

	queue := &MockVideoProcessingQueue{}

	os := &MockObjectStorage{
		VideoExists:     false,
		ThumbnailExists: false,
	}

	service := newService(os, queue)

	video := entity.CreateVideo{
		AuthorID:          "a1",
		Title:             "valid title 123",
		Description:       "valid description",
		VideoRef:          "video-123",
		VideoThumbnailRef: "thumb-123",
	}

	ok, err := service.CreateVideo(ctx, video)

	require.Error(t, err)
	require.False(t, ok)
	require.False(t, queue.Called)
}

// ======================================================
// TEST 3 — valid flow
// ======================================================

func TestCreateVideo_ValidFlow(t *testing.T) {
	ctx := context.Background()

	queue := &MockVideoProcessingQueue{}

	os := &MockObjectStorage{
		VideoExists:     true,
		ThumbnailExists: true,
	}

	service := newService(os, queue)

	video := entity.CreateVideo{
		AuthorID:          "a1",
		Title:             "valid title 123",
		Description:       "valid description",
		VideoRef:          "video-123",
		VideoThumbnailRef: "thumb-123",
		CreatedTimestamp:  int(time.Now().Unix()),
	}

	ok, err := service.CreateVideo(ctx, video)

	require.NoError(t, err)
	require.True(t, ok)
	require.True(t, queue.Called)
}
