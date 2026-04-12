package interfaces

import "context"

type IObjectStorage interface {
	DoesVideoObjectExist(ctx context.Context, videoRef string) (bool, error)
	DoesVideoThumbnailExist(ctx context.Context, thumbnailRef string) (bool, error)
}
