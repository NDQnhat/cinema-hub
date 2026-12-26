package httpx

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"

	"github.com/go-playground/validator/v10"
)

var (
	validatorOnce sync.Once
	sharedVal     *validator.Validate
)

// Validator returns the singleton validator configured to report snake_case json tag names.
func Validator() *validator.Validate {
	validatorOnce.Do(func() {
		v := validator.New()
		v.RegisterTagNameFunc(func(fld reflect.StructField) string {
			tag := fld.Tag.Get("json")
			if tag == "-" {
				return ""
			}
			name := strings.SplitN(tag, ",", 2)[0]
			if name == "" {
				return fld.Name
			}
			return name
		})
		sharedVal = v
	})
	return sharedVal
}

// ValidateStruct validates dst and returns a *ValidationError formatted as "field: message".
func ValidateStruct(dst any) error {
	err := Validator().Struct(dst)
	if err == nil {
		return nil
	}
	var ve validator.ValidationErrors
	if !errors.As(err, &ve) {
		return &ValidationError{Errors: []string{err.Error()}}
	}
	messages := make([]string, 0, len(ve))
	for _, fe := range ve {
		messages = append(messages, fmt.Sprintf("%s: %s", fe.Field(), formatFieldError(fe)))
	}
	return &ValidationError{Errors: messages}
}

func formatFieldError(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "không được để trống"
	case "email":
		return "email không hợp lệ"
	case "min":
		if fe.Kind() == reflect.String || fe.Kind() == reflect.Slice || fe.Kind() == reflect.Map {
			return fmt.Sprintf("phải có ít nhất %s ký tự/phần tử", fe.Param())
		}
		return fmt.Sprintf("phải >= %s", fe.Param())
	case "max":
		if fe.Kind() == reflect.String || fe.Kind() == reflect.Slice || fe.Kind() == reflect.Map {
			return fmt.Sprintf("không được vượt quá %s ký tự/phần tử", fe.Param())
		}
		return fmt.Sprintf("phải <= %s", fe.Param())
	case "gte":
		return fmt.Sprintf("phải >= %s", fe.Param())
	case "lte":
		return fmt.Sprintf("phải <= %s", fe.Param())
	case "gt":
		return fmt.Sprintf("phải > %s", fe.Param())
	case "lt":
		return fmt.Sprintf("phải < %s", fe.Param())
	case "oneof":
		return fmt.Sprintf("phải là một trong các giá trị: %s", fe.Param())
	case "url":
		return "URL không hợp lệ"
	default:
		if fe.Param() != "" {
			return fmt.Sprintf("không thỏa điều kiện %s=%s", fe.Tag(), fe.Param())
		}
		return fmt.Sprintf("không thỏa điều kiện %s", fe.Tag())
	}
}
