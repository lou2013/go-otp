package handler

import (
	"context"
	"go-otp/internal/user"
)

type userServiceInterface interface {
	GetUserByPhone(ctx context.Context, phone string) (*user.User, error)
	CheckUserNotExist(ctx context.Context, phone string) error
	CreateUser(ctx context.Context, user *user.User) (*user.User, error)
}
type otpServiceInterface interface {
	VerifyOTP(ctx context.Context, prefix, identifier, userOTP string) (bool, error)
	GenerateAndStoreOTP(ctx context.Context, prefix string, identifier string) (string, error)
}

type tokenServiceInterface interface {
	GenerateToken(userID string) (string, error)
}
