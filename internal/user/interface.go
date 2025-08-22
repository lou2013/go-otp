package user

import "context"

type UserRepositoryInterface interface {
	GetUserByID(ctx context.Context, id string) (*User, error)
	GetUserByPhone(ctx context.Context, phone string) (*User, error)
	CreateUser(ctx context.Context, user *User) (*User, error)
	FindAll(ctx context.Context, limit, offset int64, search string) ([]User, error)
}

type userServiceInterface interface {
	GetUserByID(ctx context.Context, id string) (*User, error)
	GetUserByPhone(ctx context.Context, phone string) (*User, error)
	CheckUserNotExist(ctx context.Context, phone string) (bool, error)
	FetchPaginatedUsers(ctx context.Context, page, limit int64, search string) ([]User, error)
}
