package validator

import (
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

func ValidateStruct(data interface{}) error {
	return validate.Struct(data)
}

func FormatValidationError(err error) map[string]string {
	errors := make(map[string]string)

	for _, err := range err.(validator.ValidationErrors) {
		field := strings.ToLower(err.Field())
		tag := err.Tag()
		param := err.Param()

		switch tag {
		case "required":
			errors[field] = field + " is required"

		case "min":
			errors[field] = field + " should be at least " + param + " characters long"

		case "max":
			errors[field] = field + " should be at most " + param + " characters long"

		case "email":
			errors[field] = "please enter a valid email address"

		case "len":
			errors[field] = field + " should be exactly " + param + " characters long"

		case "oneof":
			errors[field] = field + " must be one of: " + param
		case "hasnumber":
			errors[field] = field + " must contain at least one number"

		default:
			errors[field] = "invalid value for " + field
		}
	}

	return errors
}

func HasNumber(fl validator.FieldLevel) bool {
	str := fl.Field().String()

	for _, c := range str {
		if c >= '0' && c <= '9' {
			return true
		}

	}
	return false
}

func InitValidator() {
	validate.RegisterValidation("hasnumber", HasNumber)
}
