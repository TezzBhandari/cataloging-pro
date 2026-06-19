package utils

import (
	"testing"
)

// TestStruct is a sample struct to test generic sanitization
type TestStruct struct {
	Name     string `json:"name"`
	Email    string `json:"email,lowercase"`
	Password string `json:"password,lowercase"`
	Bio      string `json:"bio"`
}

func TestSanitizeString(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"  Hello World  ", "Hello World"},
		{"<script>alert('xss')</script>", "&lt;script&gt;alert(&#39;xss&#39;)&lt;/script&gt;"},
		{"", ""},
	}

	for _, test := range tests {
		result := sanitizeString(test.input)
		if result != test.expected {
			t.Errorf("SanitizeString(%q) = %q, want %q", test.input, result, test.expected)
		}
	}
}

func TestSanitizeStringLower(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"  Hello World  ", "hello world"},
		{"<script>alert('xss')</script>", "&lt;script&gt;alert(&#39;xss&#39;)&lt;/script&gt;"},
		{"", ""},
	}

	for _, test := range tests {
		result := sanitizeStringLower(test.input)
		if result != test.expected {
			t.Errorf("SanitizeStringLower(%q) = %q, want %q", test.input, result, test.expected)
		}
	}
}

func TestSanitizeStruct(t *testing.T) {
	testStruct := &TestStruct{
		Name:     "  John Doe  ",
		Email:    "  JOHN@EXAMPLE.COM  ",
		Password: "  MyPassword123  ",
		Bio:      "  <script>alert('xss')</script>  ",
	}

	SanitizeStruct(testStruct)

	expected := &TestStruct{
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: "mypassword123",
		Bio:      "&lt;script&gt;alert(&#39;xss&#39;)&lt;/script&gt;",
	}

	if testStruct.Name != expected.Name {
		t.Errorf("Name: got %q, want %q", testStruct.Name, expected.Name)
	}
	if testStruct.Email != expected.Email {
		t.Errorf("Email: got %q, want %q", testStruct.Email, expected.Email)
	}
	if testStruct.Password != expected.Password {
		t.Errorf("Password: got %q, want %q", testStruct.Password, expected.Password)
	}
	if testStruct.Bio != expected.Bio {
		t.Errorf("Bio: got %q, want %q", testStruct.Bio, expected.Bio)
	}
}
