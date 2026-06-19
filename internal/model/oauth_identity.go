package model

import (
	"time"

	"github.com/google/uuid"
)

type OAuthProvider string

const (
	CENTRAL OAuthProvider = "central"
)

type OAuthIdentity struct {
	ID             uuid.UUID     `json:"id" gorm:"type:uuid;primaryKey"`
	Provider       OAuthProvider `json:"provider" gorm:"column:provider"`
	ProviderUserID string        `json:"provider_user_id" gorm:"column:provider_user_id"`
	Email          string        `json:"email" gorm:"column:email"`
	EmailVerified  bool          `json:"email_verified" gorm:"column:email_verified"`
	SchemaName     string        `json:"schemaName" gorm:"column:schema_name"`
	TenantID       string        `json:"tenantId" gorm:"column:tenant_id"`
	Role           string        `json:"role" gorm:"column:role"`
	Firstname      string        `json:"firstname" gorm:"column:firstname"`
	Lastname       string        `json:"lastname" gorm:"column:lastname"`
	CreatedAt      time.Time     `json:"created_at" gorm:"column:created_at"`
	UpdatedAt      time.Time     `json:"updated_at" gorm:"column:updated_at"`
}

func (OAuthIdentity) TableName() string {
	return "oauth_identities"
}
