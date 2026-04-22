package di

import (
	"context"
	"video-platform/video-service/internals/repository/implementation/mongodb"
	"video-platform/video-service/internals/repository/interfaces"
)

func GetUserRepository(ctx context.Context) interfaces.IUserRepository {
	mongodbClient := GetMongodbClient(ctx)

	return &mongodb.UserRepository{
		DB_CONNECTION: mongodbClient,
	}
}