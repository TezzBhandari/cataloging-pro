package dto

import (
	"testing"
)

func TestRegisterRequestValidation(t *testing.T) {
	validReq := &RegisterRequest{
		FirstName:   "John",
		LastName:    "Doe",
		Email:       "john@example.com",
		Gender:      "male",
		Password:    "SecurePass123!",
		PhoneNumber: "+1-555-123-4567",
	}

	validationErr, err := validReq.Validate()
	if err != nil {
		t.Errorf("Expected no validation errors, got: %v", err)
	}
	if validationErr != nil {
		t.Errorf("Expected no validation errors, got: %v", validationErr)
	}

	invalidReq := &RegisterRequest{
		FirstName: "John",
	}

	validationErr, err = invalidReq.Validate()
	if err != nil {
		t.Errorf("Expected validation to succeed but got error: %v", err)
	}
	if validationErr == nil {
		t.Error("Expected validation errors, got none")
	}

	if validationErr["lastname"] == nil {
		t.Error("Expected lastname error")
	}
	if validationErr["email"] == nil {
		t.Error("Expected email error")
	}
	if validationErr["gender"] == nil {
		t.Error("Expected gender error")
	}
	if validationErr["password"] == nil {
		t.Error("Expected password error")
	}
	if validationErr["phone_number"] == nil {
		t.Error("Expected phone_number error")
	}
}

func TestRegisterRequestSanitize(t *testing.T) {
	req := &RegisterRequest{
		FirstName:   "  John  ",
		LastName:    "  Doe  ",
		Email:       "  JOHN@EXAMPLE.COM  ",
		Password:    "  MyPassword123  ",
		PhoneNumber: "  +1-555-123-4567  ",
	}

	req.Sanitize()

	if req.FirstName != "John" {
		t.Errorf("FirstName: got %q, want %q", req.FirstName, "John")
	}
	if req.LastName != "Doe" {
		t.Errorf("LastName: got %q, want %q", req.LastName, "Doe")
	}
	if req.Email != "john@example.com" {
		t.Errorf("Email: got %q, want %q", req.Email, "john@example.com")
	}
	if req.Password != "MyPassword123" {
		t.Errorf("Password: got %q, want %q", req.Password, "MyPassword123")
	}
	if req.PhoneNumber != "+1-555-123-4567" {
		t.Errorf("PhoneNumber: got %q, want %q", req.PhoneNumber, "+1-555-123-4567")
	}
}
