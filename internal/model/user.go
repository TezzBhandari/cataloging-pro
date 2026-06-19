package model

import (
	"time"

	"github.com/google/uuid"
)

type Gender string

const (
	Male   Gender = "male"
	Female Gender = "female"
	Other  Gender = "other"
)

var Genders []Gender = []Gender{Male, Female}

type RegistrationStepEnum string

const (
	RegistrationFlow         RegistrationStepEnum = "registration_flow"
	RegistrationStepProfile  RegistrationStepEnum = "profile"
	RegistrationStepComplete RegistrationStepEnum = "complete"
)

type UserStatus string

const (
	PendingVerification UserStatus = "pending_verification"
	Active              UserStatus = "active"
	Suspended           UserStatus = "Suspended"
)

type User struct {
	ID               uuid.UUID            `json:"id" gorm:"type:uuid;primaryKey"`
	Firstname        string               `json:"firstname" example:"tezz"`
	Lastname         string               `json:"lastname"`
	Email            string               `json:"email"`
	Gender           *Gender              `json:"gender"`
	PhoneNumber      string               `json:"phone_number"`
	AvatarUrl        *string              `json:"avatar_url"`
	LastLogin        *time.Time           `json:"last_login"`
	RegistrationStep RegistrationStepEnum `json:"registration_step"`
	Status           UserStatus           `json:"status"`
	UserAuth         *UserAuth            `json:"-"`
	CreatedAt        time.Time            `json:"created_at"`
	UpdatedAt        time.Time            `json:"last_updated_at"`
	DeletedAt        *time.Time           `json:"deleted_at"`
}

// TableName specifies the table name for GORM
func (User) TableName() string {
	return "users"
}
