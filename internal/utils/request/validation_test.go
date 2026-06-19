package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

type ValidationTestStruct struct {
	Name     string `validate:"required,min=2"`
	Email    string `validate:"required,email"`
	Age      int    `validate:"required,min=18"`
	Category string `validate:"required,oneof=admin user"`
	Password string `validate:"required,password"`
	Phone    string `validate:"required,phone"`
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name           string
		input          interface{}
		expectedErrors map[string][]string
		shouldHaveErr  bool
	}{
		{
			name: "valid struct",
			input: ValidationTestStruct{
				Name:     "John Doe",
				Email:    "john@example.com",
				Age:      25,
				Category: "user",
				Password: "SecurePass123!",
				Phone:    "+1-555-123-4567",
			},
			expectedErrors: nil,
			shouldHaveErr:  false,
		},
		{
			name: "missing required fields",
			input: ValidationTestStruct{
				Name:  "J",
				Email: "invalid-email",
				Age:   15,
			},
			expectedErrors: map[string][]string{
				"name":     {"Name must be at least 2 characters"},
				"email":    {"Email must be a valid email address"},
				"age":      {"Age must be at least 18 characters"},
				"category": {"Category is required"},
				"password": {"Password is required"},
			},
			shouldHaveErr: true,
		},
		{
			name: "invalid category",
			input: ValidationTestStruct{
				Name:     "John Doe",
				Email:    "john@example.com",
				Age:      25,
				Category: "invalid",
				Password: "SecurePass123!",
			},
			expectedErrors: map[string][]string{
				"category": {"Category must be one of: admin user"},
			},
			shouldHaveErr: true,
		},
		{
			name: "invalid password",
			input: ValidationTestStruct{
				Name:     "John Doe",
				Email:    "john@example.com",
				Age:      25,
				Category: "user",
				Password: "weak",
			},
			expectedErrors: map[string][]string{
				"password": {"Password must be at least 8 characters and include uppercase, lowercase, digit, and special character"},
			},
			shouldHaveErr: true,
		},
		{
			name: "password missing requirements",
			input: ValidationTestStruct{
				Name:     "John Doe",
				Email:    "john@example.com",
				Age:      25,
				Category: "user",
				Password: "password123", // missing uppercase and special char
			},
			expectedErrors: map[string][]string{
				"password": {"Password must be at least 8 characters and include uppercase, lowercase, digit, and special character"},
			},
			shouldHaveErr: true,
		},
		{
			name: "valid password with all requirements",
			input: ValidationTestStruct{
				Name:     "John Doe",
				Email:    "john@example.com",
				Age:      25,
				Category: "user",
				Password: "MyPass123!",
				Phone:    "+1-555-123-4567",
			},
			expectedErrors: nil,
			shouldHaveErr:  false,
		},
		{
			name: "invalid phone format",
			input: ValidationTestStruct{
				Name:     "John Doe",
				Email:    "john@example.com",
				Age:      25,
				Category: "user",
				Password: "MyPass123!",
				Phone:    "123", // too short
			},
			expectedErrors: map[string][]string{
				"phone": {"Phone must be a valid phone number (10-15 digits, can include +, spaces, hyphens, parentheses)"},
			},
			shouldHaveErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validationErr, err := Validate(tt.input)

			if tt.shouldHaveErr {
				assert.NotNil(t, validationErr)
				assert.Nil(t, err)

				// Check that all expected errors are present
				for field, expectedMessages := range tt.expectedErrors {
					assert.Contains(t, validationErr, field)
					for _, expectedMsg := range expectedMessages {
						assert.Contains(t, validationErr[field], expectedMsg)
					}
				}
			} else {
				assert.Nil(t, validationErr)
				assert.Nil(t, err)
			}
		})
	}
}
