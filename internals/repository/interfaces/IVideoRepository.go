package interfaces

import (
	"context"
	"video-platform/video-service/internals/entity"
)

type IVideoRepository interface {
	GetUserVideos(ctx context.Context, authorUserID, searchPhrase string, sortOption entity.VideoSortOption, videoCount, offset int, isToGetPrivate bool) ([]entity.PreviewUserVideo, error)
	GetVideoInfo(ctx context.Context, videoHash string) (entity.VideoInfo, error)
	GetVideoAuthorID(ctx context.Context, videoHash string) (string, error)
	SetVideoVisibility(ctx context.Context, videoHash string, visibility entity.VideoVisibilityType) error
	DeleteVideo(ctx context.Context, videoHash string) error
	AddComment(ctx context.Context, comment entity.AddComment) error
	GetUsersVideoReaction(ctx context.Context, videoHash, userID string) (entity.UserReaction, error)
	IncreaseVideoViewCount(ctx context.Context, videoHash string) error
	AddVideoToUserHistory(ctx context.Context, videoHash, userID string, timestamp int) error
}
