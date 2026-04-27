package interfaces

import "context"

type IVectorStorage interface {
	DeleteVideo(ctx context.Context, videoID string) error
	FindClosestVideos(ctx context.Context, topk int, videoEmbeddings []float32) ([]string, error)
}
