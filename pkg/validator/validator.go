package validator

import (
	"errors"
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate *validator.Validate = validator.New()

func ValidateStruct(s interface{}) error {
	err := validate.Struct(s)
	if err == nil {
		return nil
	}
	var sb strings.Builder
	for _, e := range err.(validator.ValidationErrors) {
		sb.WriteString(e.Field() + " failed validation on '" + e.Tag() + "' tag; ")
	}
	return errors.New(sb.String())
}
