package models

import "time"

const (
	CredentialTypeAPIKey             = "api_key"
	CredentialTypeSecret             = "secret"
	CredentialTypeServiceCredential  = "service_credential"

	CredentialStatusActive   = "active"
	CredentialStatusInactive = "inactive"

	UsageActionCreated     = "created"
	UsageActionRotated     = "rotated"
	UsageActionDeactivated = "deactivated"
	UsageActionUsed        = "used"
	UsageActionVerified    = "verified"
)

var ValidCredentialTypes = map[string]struct{}{
	CredentialTypeAPIKey:            {},
	CredentialTypeSecret:            {},
	CredentialTypeServiceCredential: {},
}

type Credential struct {
	ID             string     `json:"id"`
	OrganizationID string     `json:"organization_id"`
	Name           string     `json:"name"`
	Type           string     `json:"type"`
	Prefix         string     `json:"prefix"`
	Status         string     `json:"status"`
	Version        int        `json:"version"`
	CreatedBy      *string    `json:"created_by,omitempty"`
	UsageCount     int64      `json:"usage_count"`
	LastUsedAt     *time.Time `json:"last_used_at,omitempty"`
	RotatedAt      *time.Time `json:"rotated_at,omitempty"`
	DeactivatedAt  *time.Time `json:"deactivated_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type CreateCredentialRequest struct {
	Name             string         `json:"name"`
	Type             string         `json:"type"`
	OrganizationSlug string         `json:"organization_slug,omitempty"`
	Metadata         map[string]any `json:"metadata,omitempty"`
}

type CreateCredentialResponse struct {
	Credential Credential `json:"credential"`
	Value      string     `json:"value"`
}

type RotateCredentialResponse struct {
	Credential Credential `json:"credential"`
	Value      string     `json:"value"`
}

type UseCredentialRequest struct {
	Purpose  string         `json:"purpose,omitempty"`
	Metadata map[string]any `json:"metadata,omitempty"`
}

type VerifyCredentialRequest struct {
	Value    string         `json:"value"`
	Purpose  string         `json:"purpose,omitempty"`
	Metadata map[string]any `json:"metadata,omitempty"`
}

type CredentialUsage struct {
	ID        string         `json:"id"`
	Action    string         `json:"action"`
	ActorID   *string        `json:"actor_id,omitempty"`
	Purpose   string         `json:"purpose,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
}
