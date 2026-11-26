package utils

import "gopkg.in/go-playground/validator.v9"

var requestValidator = validator.New()

// Validate reports the constraints a request payload violates, if any.
func Validate(i interface{}) error {
	return requestValidator.Struct(i)
}
