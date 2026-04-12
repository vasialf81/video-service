package interfaces

import (
	"context"
	"video-platform/video-service/internals/entity"
)

type IVideoService interface {
	CreateVideo(ctx context.Context, videoInfo entity.CreateVideo) (bool, error)
}
