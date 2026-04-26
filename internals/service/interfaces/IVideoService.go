package interfaces

import (
	"context"
	"video-platform/video-service/internals/entity"
)

type IVideoService interface {
	CreateVideo(ctx context.Context, videoInfo entity.CreateVideo) (bool, error)
	GetUserVideos(
		ctx context.Context,
		userID, authorUserID, searchPhrase string,
		sortOption, videoCount, offset int,
	) ([]entity.PreviewUserVideo, error)

	DeleteVideo(ctx context.Context, videoHash string, userID string) error
	UpdateVideoVisibility(ctx context.Context, videoHash string, userID string, desiredVisbility int) error
	AddComment(ctx context.Context, comment entity.AddComment) error
}
