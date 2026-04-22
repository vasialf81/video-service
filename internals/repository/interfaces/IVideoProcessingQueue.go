package interfaces

import (
	"context"
	"video-platform/video-service/internals/entity"
)

// interface for pushing video into the queue to further async processing
type IVideoProcessingQueue interface {
	PushVideo(ctx context.Context, authorEmail string, createVideo entity.CreateVideo) error
}
