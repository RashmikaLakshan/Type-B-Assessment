package errors

import (
	"fmt"
)

const (
	DomainError     = "DOMAIN"
	ValidationError = "VALIDATION"
)

type GeneralError struct {
	Message string `json:"message"`
	Type    string `json:"type"`
}

func (e GeneralError) Error() string {
	return fmt.Sprintf("Error Occurred: %+v", e.Message)
}

func NewValidationError(message string) GeneralError {
	return GeneralError{
		Message: message,
		Type:    ValidationError,
	}
}

func NewDomainError(message string) GeneralError {
	return GeneralError{
		Message: message,
		Type:    DomainError,
	}
}
