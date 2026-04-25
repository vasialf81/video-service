package interfaces

import "context"

type IObjectStorage interface {
	DoesVideoObjectExist(ctx context.Context, videoRef string) (bool, error)
	DoesVideoThumbnailExist(ctx context.Context, thumbnailRef string) (bool, error)
	DeleteVideoObject(ctx context.Context, videoKey string) error
	DeleteVideoThumbnailObject(ctx context.Context, thumbnailKey string) error
}
