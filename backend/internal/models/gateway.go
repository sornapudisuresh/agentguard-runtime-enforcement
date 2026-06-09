package models

type GatewayPolicyInput struct {
	Method         string   `json:"method"`
	Path           string   `json:"path"`
	Authenticated  bool     `json:"authenticated"`
	UserID         string   `json:"user_id,omitempty"`
	Email          string   `json:"email,omitempty"`
	Roles          []string `json:"roles"`
	OrganizationID string   `json:"organization_id,omitempty"`
}

type GatewayPolicyResult struct {
	Allow      bool   `json:"allow"`
	Policy     string `json:"policy"`
	DenyReason string `json:"deny_reason"`
}
