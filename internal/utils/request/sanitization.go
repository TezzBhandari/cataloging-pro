package utils

import (
	"context"
	"html"
	"reflect"
	"strings"

	"github.com/TejendraSinghBhandari/loksewa/pkg/logger"
)

func sanitizeString(s string) string {
	return html.EscapeString(strings.TrimSpace(s))
}

func sanitizeStringLower(s string) string {
	return strings.ToLower(html.EscapeString(strings.TrimSpace(s)))
}

// SanitizeStruct sanitizes all string fields in a struct using reflection
// e.g, {
// " name "
// }  --> {
// "name"
// }
// " <name> "
// }  --> {
// "&lt;name&gt;"
// }

func SanitizeStruct(v any) {
	val := reflect.ValueOf(v)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	if val.Kind() != reflect.Struct {
		logger.Get().Info(context.TODO(), "Provided value is not a struct, skipping sanitization.")
		return
	}

	typ := val.Type()
	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)
		fieldType := field.Type()

		if fieldType.Kind() == reflect.String && field.CanSet() {
			currentValue := field.String()
			if currentValue != "" {
				structField := typ.Field(i)
				if strings.Contains(structField.Tag.Get("json"), "lowercase") {
					field.SetString(sanitizeStringLower(currentValue))
				} else {
					field.SetString(sanitizeString(currentValue))
				}
			}
		}
	}
}
