package otp

import (
	"time"
)

const (
	RegistrationPrefix = "registration:"
	LoginPrefix        = "login:"

	otpKeyPrefix       = "otp:"
	rateLimitKeyPrefix = "rate-limit:otp:"

	rateLimitWindow   = 10 * time.Minute
	otpExpirationTime = 2 * time.Minute

	maxRequestsPerWindow = 3
)
