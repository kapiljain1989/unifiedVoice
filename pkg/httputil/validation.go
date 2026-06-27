package httputil

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"

	apperrors "github.com/unifiedvoice/pkg/errors"
)

func BindAndValidate[T any](c *gin.Context) (T, error) {
	var req T
	if err := c.ShouldBindJSON(&req); err != nil {
		return req, toValidationError(err)
	}
	return req, nil
}

func toValidationError(err error) *apperrors.AppError {
	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		fields := make(map[string]string, len(ve))
		for _, fe := range ve {
			fields[jsonFieldName(fe)] = validationMessage(fe)
		}
		return apperrors.InvalidInput("validation failed", map[string]interface{}{
			"fields": fields,
		})
	}
	return apperrors.InvalidInput(err.Error())
}

func jsonFieldName(fe validator.FieldError) string {
	return strings.ToLower(fe.Field())
}

func validationMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "required"
	case "email":
		return "must be a valid email"
	case "min":
		return "minimum length " + fe.Param()
	case "max":
		return "maximum length " + fe.Param()
	case "oneof":
		return "must be one of: " + fe.Param()
	case "url":
		return "must be a valid URL"
	case "uuid":
		return "must be a valid UUID"
	default:
		return "invalid value"
	}
}
