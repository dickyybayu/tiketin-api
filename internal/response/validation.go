package response

import (
	"strings"

	"github.com/go-playground/validator/v10"
)

type ValidationErrorResponse struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func FormatValidationError(err error) []ValidationErrorResponse {
	var errors []ValidationErrorResponse

	validationErrors, ok := err.(validator.ValidationErrors)
	if !ok {
		return []ValidationErrorResponse{
			{
				Field:   "request",
				Message: err.Error(),
			},
		}
	}

	for _, fieldError := range validationErrors {
		field := strings.ToLower(fieldError.Field())

		errors = append(errors, ValidationErrorResponse{
			Field:   field,
			Message: getValidationMessage(field, fieldError.Tag(), fieldError.Param()),
		})
	}

	return errors
}

func getValidationMessage(field string, tag string, param string) string {
	switch tag {
	case "required":
		return field + " is required"
	case "email":
		return field + " must be a valid email"
	case "min":
		return field + " must be at least " + param + " characters"
	case "max":
		return field + " must be at most " + param + " characters"
	case "oneof":
		return field + " must be one of: " + param
	default:
		return field + " is invalid"
	}
}
