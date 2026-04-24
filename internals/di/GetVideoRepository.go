package di

import (
	"context"
	"video-platform/video-service/internals/repository/implementation/mongodb"
	"video-platform/video-service/internals/repository/interfaces"
)

func GetVideoRepository(ctx context.Context) interfaces.IVideoRepository {
	mongodbClient := GetMongodbClient(ctx)

	return &mongodb.VideoRepository{
		DB_CONNECTION: mongodbClient,
	}
}
