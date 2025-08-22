package apperr

import "fmt"

type AppError struct {
	Code        int
	HttpMessage string
	Message     string
	Err         error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("AppError: %s", e.Err.Error())
	}
	return "AppError: an unknown error occurred"
}

func New(code int, httpMessage string, message string, err error) *AppError {
	if message == "" {
		message = httpMessage
	}
	return &AppError{
		Code:        code,
		Message:     message,
		HttpMessage: httpMessage,
		Err:         err,
	}
}
