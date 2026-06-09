package models

type AuthorizeRequest struct {
	User             string         `json:"user"`
	Action           string         `json:"action"`
	Resource         string         `json:"resource"`
	Context          map[string]any `json:"context"`
	OrganizationSlug string         `json:"organization_slug,omitempty"`
}

type AuthorizeAllowResponse struct {
	Decision string `json:"decision"`
	Policy   string `json:"policy"`
}

type AuthorizeDenyResponse struct {
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
}

type OPAInput struct {
	User           string         `json:"user"`
	Role           string         `json:"role"`
	Roles          []string       `json:"roles"`
	Action         string         `json:"action"`
	Resource       string         `json:"resource"`
	Context        map[string]any `json:"context"`
	OrganizationID string         `json:"organization_id,omitempty"`
}

type OPAResult struct {
	Allow         bool   `json:"allow"`
	NeedsApproval bool   `json:"needs_approval"`
	Policy        string `json:"policy"`
	DenyReason    string `json:"deny_reason"`
}
