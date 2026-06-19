package model

import (
	"time"

	"github.com/google/uuid"
)

// AuthType represents the auth type enum
type AuthType string

const (
	AuthTypePassword AuthType = "password"
	AuthTypeOAuth    AuthType = "oauth"
	AuthTypeCombine  AuthType = "combine"
)

// UserAuth represents the user_auths table
type UserAuth struct {
	ID             uuid.UUID  `json:"id" gorm:"type:uuid;primaryKey"`
	UserID         uuid.UUID  `json:"user_id" gorm:"column:user_id;type:uuid"`
	Password       *string    `json:"-"` // Hidden from JSON serialization for security
	AuthType       AuthType   `json:"auth_type"`
	AuthProvider   *string    `json:"auth_provider,omitempty"`
	AuthProviderID *string    `json:"auth_provider_id,omitempty"`
	IsActive       bool       `json:"is_active"`
	LastUsed       *time.Time `json:"last_used,omitempty"`
}

// TableName specifies the table name for GORM
func (UserAuth) TableName() string {
	return "user_auths"
}
