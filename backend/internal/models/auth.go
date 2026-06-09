package models

import "time"

const (
	RoleAdmin    = "Admin"
	RoleDoctor   = "Doctor"
	RoleSupport  = "Support"
	RoleAIAgent  = "AI-Agent"
	RoleApprover = "Approver"
)

var ValidRoles = map[string]struct{}{
	RoleAdmin:    {},
	RoleDoctor:   {},
	RoleSupport:  {},
	RoleAIAgent:  {},
	RoleApprover: {},
}

type Organization struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	CreatedAt time.Time `json:"created_at"`
}

type User struct {
	ID             string    `json:"id"`
	OrganizationID string    `json:"organization_id"`
	Email          string    `json:"email"`
	Roles          []string  `json:"roles"`
	CreatedAt      time.Time `json:"created_at"`
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
	TokenType    string `json:"token_type"`
}

type AuthResponse struct {
	Tokens TokenPair `json:"tokens"`
	User   User      `json:"user"`
}
