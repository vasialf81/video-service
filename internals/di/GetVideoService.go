package di

import (
	"context"
	"video-platform/video-service/internals/service/implementation"
	"video-platform/video-service/internals/service/interfaces"
)

func GetVideoService(ctx context.Context, isDev bool) interfaces.IVideoService {
	objectStorage := GetObjectStorage(ctx, isDev)
	videoProcessingQueue := GetVideoProcessingQueue(ctx, isDev)
	userRepository := GetUserRepository(ctx)

	return &implementation.VideoService{
		ObjectStorage: objectStorage,
		VideoProcessingQueue: videoProcessingQueue,
		UserRepository: userRepository,
	}
}