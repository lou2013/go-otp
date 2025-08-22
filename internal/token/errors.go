package token

import (
	"go-otp/internal/apperr"
	"net/http"
)

func ErrFailedToCreateToken(err error) *apperr.AppError {
	return apperr.New(http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), "failed to create token", err)
}
