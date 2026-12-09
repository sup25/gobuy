package utils

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

func FormatValidationErrors(err error) []string {
	errors := make([]string, 0)

	if validatorErrs, ok := err.(validator.ValidationErrors); ok {
		for _, e := range validatorErrs {
			errors = append(errors,
				fmt.Sprintf("Field '%s' failed validation: %s", e.Field(), e.Tag()))
		}
	} else {
		errors = append(errors, err.Error())
	}

	return errors
}
