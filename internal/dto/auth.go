package dto

import (
	// "slices"

	appErrors "github.com/TejendraSinghBhandari/loksewa/internal/errors"
	"github.com/TejendraSinghBhandari/loksewa/internal/model"
	utils "github.com/TejendraSinghBhandari/loksewa/internal/utils/request"
)

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

func (t *LoginRequest) Sanitize() {
	utils.SanitizeStruct(t)
}

type RegisterRequest struct {
	FirstName    string       `json:"firstname" validate:"required,min=2,max=50"`
	LastName     string       `json:"lastname" validate:"required,min=2,max=50"`
	Email        string       `json:"email,lowercase" validate:"required,email"`
	Gender       model.Gender `json:"gender" validate:"required,oneof=male female other"`
	Password     string       `json:"password" validate:"required,password"`
	ProfileImage string       `json:"profile_image"`
	PhoneNumber  string       `json:"phone_number" validate:"required,phone"`
}

type AuthTokens struct {
	RefreshToken string `json:"refresh_token"`
	AccessToken  string `json:"access_token"`
	RedirectTo   string `json:"redirect_to,omitempty"`
}

func (u *RegisterRequest) Sanitize() {
	utils.SanitizeStruct(u)
}

func (u *RegisterRequest) Validate() (appErrors.InvalidInputErr, error) {
	return utils.Validate(u)
}

func (l *LoginRequest) Validate() (appErrors.InvalidInputErr, error) {
	return utils.Validate(l)
}
