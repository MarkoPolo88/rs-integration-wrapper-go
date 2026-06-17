package exceptions

import "fmt"

type RSIntegrationError struct {
	Message string
	Code    int
}

func NewRSIntegrationError(message string, code int) *RSIntegrationError {
	return &RSIntegrationError{Message: message, Code: code}
}

func (e *RSIntegrationError) Error() string {
	return fmt.Sprintf("rs integration error (%d): %s", e.Code, e.Message)
}

func (e *RSIntegrationError) GetCode() int {
	return e.Code
}

func (e *RSIntegrationError) GetMessage() string {
	return e.Message
}
