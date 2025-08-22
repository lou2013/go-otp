package helpers

import (
	"github.com/go-playground/validator"
	"github.com/nyaruka/phonenumbers"
)

func phoneValidation(fl validator.FieldLevel) bool {
	phone := fl.Field().String()
	num, err := phonenumbers.Parse(phone, "IR")
	if err != nil {
		return false
	}
	return phonenumbers.IsValidNumber(num)
}

func CreateGoValidate() *validator.Validate {
	validate := validator.New()
	validate.RegisterValidation("phone", phoneValidation)
	return validate
}
