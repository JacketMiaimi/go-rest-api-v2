// Общий пакет для вывода ответа

package resp

import (
	"fmt"
	"github.com/go-playground/validator"
	"strings"
)

type Response struct {
	Status string `json:"status"` // Ok, Error
	Error  string `json:"error,omitempty"`
}

// Ответы для статуса
const (
	StatusOk    = "Ok"
	StatusError = "Error"
)

func Error(msg string) Response {
	return Response{
		Status: StatusError,
		Error:  msg,
	}
}

func OK() Response {
	return Response{
		Status: StatusOk,
	}
}

func ValidationError(errs validator.ValidationErrors) Response {
	var errMsgs []string

	for _, err := range errs {
		switch err.ActualTag() { // Возвращает тег, который не прошел валидацию
		case "required":
			errMsgs = append(errMsgs, fmt.Sprintf("filed %s is a a required field", err.Field()))
		case "url":
			errMsgs = append(errMsgs, fmt.Sprintf("filed %s is not a valid URL", err.Field()))
		default:
			errMsgs = append(errMsgs, fmt.Sprintf("filed %s is not valid", err.Field()))
		}
	}

	return Response{
		Status: StatusError,
		Error:  strings.Join(errMsgs, ", "),
	}
}
