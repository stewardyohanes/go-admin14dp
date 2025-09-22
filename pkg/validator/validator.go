package validator

import (
	"github.com/go-playground/validator/v10"
)

type Validator interface {
    Validate(s interface{}) error
}

type validatorImpl struct {
    validator *validator.Validate
}

func New() Validator {
    return &validatorImpl{
        validator: validator.New(),
    }
}

func (v *validatorImpl) Validate(s interface{}) error {
    return v.validator.Struct(s)
}