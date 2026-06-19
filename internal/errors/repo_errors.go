package errors

import "errors"

var (
	ErrEmailAlreadyExists       = errors.New("email already exists")
	ErrPhoneNumberAlreadyExists = errors.New("phone number already exists")
	ErrUserNotFound             = errors.New("user not found")
)

// ---------- OAuth Identity Error ----------
var (
	ErrIdentityNotFound      = errors.New("oauth identity not found")
	ErrIdentityAlreadyExists = errors.New("oauth identity already exists")
)
