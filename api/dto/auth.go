package dto

type RegistrationOtp struct {
	Phone string `json:"phone" validate:"required,phone"`
}

type RegistrationVerify struct {
	Otp   string `json:"otp" validate:"required"`
	Phone string `json:"phone" validate:"required,phone"`
}

type LoginDto struct {
	Phone string `json:"phone" validate:"required,phone"`
}

type LoginVerify struct {
	Otp   string `json:"otp" validate:"required"`
	Phone string `json:"phone" validate:"required,phone"`
}

type AuthVerifyResponse struct {
	Jwt string `json:"jwt"`
}
