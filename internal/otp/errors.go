package otp

import (
	"go-otp/internal/apperr"
	"net/http"
)

func ErrRateLimit(err error) *apperr.AppError {
	return apperr.New(http.StatusTooManyRequests, "You have made too many requests. Please try again later.", "", err)
}

func ErrStoreOTP(err error) *apperr.AppError {
	return apperr.New(http.StatusInternalServerError, "Could not process your request at this time.", "err setting otp", err)
}

func ErrGetOTP(err error) *apperr.AppError {
	return apperr.New(http.StatusInternalServerError, "Could not process your request at this time.", "err getting otp", err)
}

func ErrInvalidOTP(err error) *apperr.AppError {
	return apperr.New(http.StatusUnauthorized, "The OTP provided is invalid or has expired.", "", err)
}

func ErrGenerateOTP(err error) *apperr.AppError {
	return apperr.New(http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), "Failed to generate otp", err)
}

func ErrFailedExecPipeLine(err error) *apperr.AppError {
	return apperr.New(http.StatusInternalServerError, http.StatusText(http.StatusInternalServerError), "Failed to exec PipeLine.", err)
}
