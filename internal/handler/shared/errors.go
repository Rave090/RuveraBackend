package shared

import (
	"errors"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/pravakarpaudel/RuveraAi/pkg/apierror"
)

func ToAppError(err error) *apierror.AppError {
	var appErr *apierror.AppError
	if errors.As(err, &appErr) {
		return appErr
	}
	return apierror.ServerError()
}

func BindingErrors(err error) map[string]string {
	details := make(map[string]string)
	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		for _, fe := range ve {
			details[strings.ToLower(fe.Field())] = validationMsg(fe.Tag())
		}
		return details
	}
	details["request"] = err.Error()
	return details
}

func validationMsg(tag string) string {
	switch tag {
	case "required":
		return "This field is required"
	case "email":
		return "Invalid email format"
	case "min":
		return "Value is too short"
	case "max":
		return "Value is too long"
	case "oneof":
		return "Invalid value"
	default:
		return "Invalid value"
	}
}
