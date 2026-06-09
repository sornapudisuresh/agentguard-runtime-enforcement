package models

type AgentExecuteRequest struct {
	Agent            string  `json:"agent"`
	Tool             string  `json:"tool"`
	Amount           float64 `json:"amount"`
	OrganizationSlug string  `json:"organization_slug,omitempty"`
	OrderID          string  `json:"order_id,omitempty"`
}

type AgentExecuteResponse struct {
	Status        string `json:"status"`
	Decision      string `json:"decision"`
	Policy        string `json:"policy,omitempty"`
	Reason        string `json:"reason,omitempty"`
	NeedsApproval bool   `json:"needs_approval"`
	Agent         string `json:"agent"`
	Tool          string `json:"tool"`
	Amount        float64 `json:"amount"`
	RefundID      string `json:"refund_id,omitempty"`
	WorkflowID    string `json:"workflow_id,omitempty"`
}

type AgentPolicyInput struct {
	Agent  string  `json:"agent"`
	Tool   string  `json:"tool"`
	Amount float64 `json:"amount"`
	Role   string  `json:"role"`
}
