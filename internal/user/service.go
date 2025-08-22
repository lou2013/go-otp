package user

import (
	"context"
	"errors"
	"go-otp/internal/apperr"
	"net/http"
	"strings"
)

type ServiceConfigurationFunction func(u *userService) error

type userService struct {
	userRepository UserRepositoryInterface
}

func (us *userService) FindById(ctx context.Context, id string) (*User, error) {
	if id == "" {
		return nil, ErrEmptyID(nil)
	}
	user, err := us.userRepository.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (us *userService) GetUserByPhone(ctx context.Context, phone string) (*User, error) {
	user, err := us.userRepository.GetUserByPhone(ctx, phone)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (us *userService) CheckUserNotExist(ctx context.Context, phone string) error {
	_, err := us.userRepository.GetUserByPhone(ctx, phone)
	if err != nil {
		var aperr *apperr.AppError
		if errors.As(err, &aperr) {
			if aperr.Code == http.StatusNotFound {
				return nil
			}
			return err
		}
		return err
	}
	return ErrUserAlreadyExists(nil)
}

func (us *userService) FetchPaginatedUsers(ctx context.Context, page, limit int64, search string) ([]User, error) {
	if limit > 100 {
		limit = 100
	}
	offset := (page - 1) * limit
	cleanSearch := strings.TrimSpace(search)
	return us.userRepository.FindAll(ctx, limit, offset, cleanSearch)
}

func (us *userService) CreateUser(ctx context.Context, user *User) (*User, error) {
	return us.userRepository.CreateUser(ctx, user)
}

func NewUserService(cfgs ...ServiceConfigurationFunction) (*userService, error) {
	ums := userService{}
	for _, cfg := range cfgs {
		if err := cfg(&ums); err != nil {
			return nil, err
		}
	}
	return &ums, nil
}

func WithUserRepository(ur UserRepositoryInterface) ServiceConfigurationFunction {
	return func(u *userService) error {
		u.userRepository = ur
		return nil
	}
}
