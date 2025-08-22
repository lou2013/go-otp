package validator

import (
	"fmt"

	"github.com/go-playground/validator"
	govalidator "github.com/go-playground/validator"
)

type ValidationConfiguration func(*Validation) error
type Validation struct {
	Validator *govalidator.Validate
}

func NewValidation(cfgs ...ValidationConfiguration) (*Validation, error) {
	v := &Validation{}
	for _, cfg := range cfgs {
		if err := cfg(v); err != nil {
			return nil, err
		}
	}
	return v, nil
}

func WithValidator(validator *govalidator.Validate) ValidationConfiguration {
	return func(v *Validation) error {
		v.Validator = validator
		return nil
	}
}

func (v *Validation) Validate(req any) []string {
	var validationErrors []string

	if err := v.Validator.Struct(req); err != nil {
		for _, err := range err.(validator.ValidationErrors) {
			// Create a more user-friendly error message
			field := err.Field()
			tag := err.Tag()
			param := err.Param()
			validationErrors = append(validationErrors,
				fmt.Sprintf("Field '%s' failed validation on the '%s' tag with value '%s'", field, tag, param))
		}
		return validationErrors
	}
	return validationErrors
}
