package utils

import (
	stdErrors "errors"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"unicode"

	appErrors "github.com/TejendraSinghBhandari/loksewa/internal/errors"
	"github.com/go-playground/validator/v10"
)

var validate = validator.New(validator.WithRequiredStructEnabled())
var once sync.Once

// Compile regex patterns once for better performance
var (
	phoneRegex = regexp.MustCompile(`^\+?[\d\s\-\(\)]{10,15}$`)
)

func init() {
	once.Do(func() {
		validate = validator.New(validator.WithRequiredStructEnabled())

		validate.RegisterValidation("password", validatePassword)
		validate.RegisterValidation("phone", validatePhone)
	})
}

// validatePassword checks if password meets complexity requirements:
// - at least 8 characters
// - at least one uppercase letter
// - at least one lowercase letter
// - at least one digit
// - at least one special character
func validatePassword(fl validator.FieldLevel) bool {
	password := fl.Field().String()

	if len(password) < 8 {
		return false
	}

	var (
		hasUpper   bool
		hasLower   bool
		hasDigit   bool
		hasSpecial bool
	)

	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsDigit(char):
			hasDigit = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}

	return hasUpper && hasLower && hasDigit && hasSpecial
}

// validatePhone checks if phone number is valid
// - allows +, digits, spaces, hyphens, parentheses
// - length between 10-15 characters
func validatePhone(fl validator.FieldLevel) bool {
	phone := fl.Field().String()
	return phoneRegex.MatchString(phone)
}

func Validate(t any) (appErrors.InvalidInputErr, error) {
	err := validate.Struct(t)
	if err != nil {
		var validateErrs validator.ValidationErrors
		if stdErrors.As(err, &validateErrs) {
			return transformIntoInvalidInputErr(t, validateErrs), nil
		}
		return nil, err
	}
	return nil, nil
}

// getJSONTagName returns the json tag name for a struct field, falling back to the field name.
func getJSONTagName(t any, fieldName string) string {
	val := reflect.ValueOf(t)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}
	typ := val.Type()
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if field.Name == fieldName {
			jsonTag := field.Tag.Get("json")
			if jsonTag != "" {
				parts := strings.Split(jsonTag, ",")
				if parts[0] != "" {
					return parts[0]
				}
			}
			break
		}
	}
	return strings.ToLower(fieldName)
}

// Transform validation errors into apps InvalidInputErr
func transformIntoInvalidInputErr(t any, validationErrs validator.ValidationErrors) appErrors.InvalidInputErr {
	validationErrors := make(appErrors.InvalidInputErr)
	for _, fieldErr := range validationErrs {
		fieldName := fieldErr.Field()
		key := getJSONTagName(t, fieldName)
		tag := fieldErr.Tag()

		var message string
		switch tag {
		case "required":
			message = fieldName + " is required"
		case "email":
			message = fieldName + " must be a valid email address"
		case "min":
			message = fieldName + " must be at least " + fieldErr.Param() + " characters"
		case "max":
			message = fieldName + " must not exceed " + fieldErr.Param() + " characters"
		case "oneof":
			message = fieldName + " must be one of: " + fieldErr.Param()
		case "password":
			message = fieldName + " must be at least 8 characters and include uppercase, lowercase, digit, and special character"
		case "phone":
			message = fieldName + " must be a valid phone number (10-15 digits, can include +, spaces, hyphens, parentheses)"
		default:
			message = fieldName + " is invalid"
		}
		validationErrors[key] = append(validationErrors[key], message)
	}

	return validationErrors
}
