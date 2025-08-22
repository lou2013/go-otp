package user

import (
	"go-otp/internal/apperr"
	"net/http"
)

func ErrUserNotFound(err error) *apperr.AppError {
	return apperr.New(http.StatusNotFound, "User Not Found", "", err)
}

func ErrInvalidID(err error) *apperr.AppError {
	return apperr.New(http.StatusBadRequest, "Requested Id is invalid", "", err)
}

func ErrEmptyID(err error) *apperr.AppError {
	return apperr.New(http.StatusBadRequest, "Requested Id cant be empty", "", err)
}

func ErrUserAlreadyExists(err error) *apperr.AppError {
	return apperr.New(http.StatusConflict, "user already exists", "", err)
}
