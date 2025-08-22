package dto

import (
	"go-otp/internal/user"
	"time"
)

type UserDto struct {
	ID               string    `json:"id"`
	Phone            string    `json:"phone"`
	CreatedAt        time.Time `json:"createdAt"`
	UpdatedAt        time.Time `json:"updatedAt"`
	RegistrationDate time.Time `json:"registrationDate"`
}

func ToUserResponseDto(u *user.User) *UserDto {
	return &UserDto{
		ID:               u.ID.Hex(),
		Phone:            u.Phone,
		CreatedAt:        u.CreatedAt,
		UpdatedAt:        u.UpdatedAt,
		RegistrationDate: u.RegistrationDate,
	}
}
