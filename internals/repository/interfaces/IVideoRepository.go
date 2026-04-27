package interfaces

import (
	"context"
	"video-platform/video-service/internals/api/grpc/pb"
	"video-platform/video-service/internals/entity"
)

type IVideoRepository interface {
	GetUserVideos(ctx context.Context, authorUserID, searchPhrase string, sortOption entity.VideoSortOption, videoCount, offset int, isToGetPrivate bool) ([]entity.PreviewUserVideo, error)
	GetVideoInfo(ctx context.Context, videoHash string) (entity.VideoInfo, error)
	GetVideoAuthorID(ctx context.Context, videoHash string) (string, error)
	SetVideoVisibility(ctx context.Context, videoHash string, visibility entity.VideoVisibilityType) error
	DeleteVideo(ctx context.Context, videoHash string) error
	AddComment(ctx context.Context, comment entity.AddComment) (string, error)
	GetUsersVideoReaction(ctx context.Context, videoID, userID string) (entity.UserReaction, error)
	IncreaseVideoViewCount(ctx context.Context, videoHash string) error
	IncreaseVideoCommentsCount(ctx context.Context, videoHash string) error
	AddVideoToUserHistory(ctx context.Context, videoHash, userID string, timestamp int) error
	GetVideoComments(ctx context.Context, videoHash string, offset int, count int) ([]*pb.VideoComment, error)
	GetUserHistory(ctx context.Context, userID string, offset int, count int) ([]entity.PreviewUserVideo, error)
	GetVideoEmbeddings(ctx context.Context, videoHashes []string) ([][]float32, error)
	GetUserLikedVideos(ctx context.Context, userID string) ([]entity.PreviewUserVideo, error)
	GetUserSubscriptions(ctx context.Context, userID string) ([]string, error)
	GetPreviewUserVideoInfo(ctx context.Context, videoIds []string) ([]entity.PreviewUserVideo, error)
	SetUserVideoReaction(ctx context.Context, userID string, videoId string, reaction entity.UserReaction, timestamp int) error
	SubscribeToUser(ctx context.Context, userID string, subscriptionUserID string, timestamp int) (bool, error)
	IncreaseSubscriptionCount(ctx context.Context, userID string, count int) error
	SearchVideos(ctx context.Context, searchPhrase string, videoCount, offset int, isToGetPrivate bool) ([]entity.PreviewUserVideo, error)
}
