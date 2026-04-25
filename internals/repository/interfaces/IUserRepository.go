package interfaces

import (
	"context"
	"video-platform/video-service/internals/entity"
)

type IUserRepository interface {
	GetUserEmail(context context.Context, userID string) (string, error)
	GetUserType(context context.Context, userID string) (entity.UserType, error)
	DecreaseUserVideoCount(ctx context.Context, userID string) error
}
