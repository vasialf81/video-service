package interfaces

import (
	"context"
	"video-platform/video-service/internals/entity"
)

type IVideoRepository interface {
	GetUserVideos(ctx context.Context, authorUserID, searchPhrase string, sortOption entity.VideoSortOption, videoCount, offset int, isToGetPrivate bool) ([]entity.PreviewUserVideo, error)
}
