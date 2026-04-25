package interfaces

import "context"

type IVectorStorage interface {
	DeleteVideo(ctx context.Context, videoID string) error
}
