package common

import (
	"reflect"
	"regexp"

	"github.com/go-playground/validator/v10"
)

var Validator *validator.Validate

func InitValidator() {

	Validator = validator.New()

	Validator.RegisterValidation("alphaSpace", alphaSpace)

	// use tag json as return field on response api
	Validator.RegisterTagNameFunc(func(fld reflect.StructField) string {
		tag := fld.Tag.Get("json")
		if tag == "-" {
			return ""
		}
		return tag
	})
}

func ValidateRequest(payload interface{}) ([]map[string]string, error) {
	// validasi input
	if err := Validator.Struct(payload); err != nil {
		var errors []map[string]string
		for _, err := range err.(validator.ValidationErrors) {
			errors = append(errors, map[string]string{
				"field":   err.Field(),
				"message": ValidationErrorMessage(err),
			})
		}

		return errors, err
	}

	return nil, nil
}

func ValidationErrorMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return fe.Field() + " is required"
	case "email":
		return "Invalid email format"
	case "min":
		return fe.Field() + " must be at least " + fe.Param() + " characters"
	case "max":
		return fe.Field() + " must be at most " + fe.Param() + " characters"
	case "numeric":
		return fe.Field() + " must contain only digits"
	case "alphaSpace":
		return fe.Field() + " must contain only alphabet"
	default:
		return fe.Field() + " is invalid"
	}
}

func alphaSpace(fl validator.FieldLevel) bool {
	value := fl.Field().String()
	re := regexp.MustCompile(`^[A-Za-z\s]+$`)
	return re.MatchString(value)
}
