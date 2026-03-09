package validator

import (
	"regexp"

	"github.com/go-playground/validator/v10"
)

// RegisterCustomValidators registers custom validation rules
func (cv *CustomValidator) RegisterCustomValidators() {
	cv.validator.RegisterValidation("phone", validatePhone)
	cv.validator.RegisterValidation("username", validateUsername)
}

// validatePhone validates Indonesian phone numbers
func validatePhone(fl validator.FieldLevel) bool {
	phone := fl.Field().String()
	// Indonesian phone format: 08xx-xxxx-xxxx or +628xx-xxxx-xxxx
	matched, _ := regexp.MatchString(`^(\+62|62|0)[0-9]{9,12}$`, phone)
	return matched
}

// validateUsername validates username format
func validateUsername(fl validator.FieldLevel) bool {
	username := fl.Field().String()
	// Username: alphanumeric, underscore, hyphen, 3-20 chars
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9_-]{3,20}$`, username)
	return matched
}
