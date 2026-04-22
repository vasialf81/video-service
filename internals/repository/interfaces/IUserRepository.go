package interfaces

import "context"

type IUserRepository interface {
	GetUserEmail(context context.Context, userID string) (string, error)
}