package models

import "time"

const (
	RefundStatusPending  = "PENDING"
	RefundStatusApproved = "APPROVED"
	RefundStatusRejected = "REJECTED"
	RefundStatusExecuted = "EXECUTED"
)

type RefundRequest struct {
	ID              string     `json:"id"`
	OrganizationID  string     `json:"organization_id"`
	WorkflowID      string     `json:"workflow_id"`
	RunID           string     `json:"run_id,omitempty"`
	Agent           string     `json:"agent"`
	OrderID         string     `json:"order_id"`
	Amount          float64    `json:"amount"`
	Reason          string     `json:"reason"`
	Status          string     `json:"status"`
	PolicyDecision  string     `json:"policy_decision,omitempty"`
	NeedsApproval   bool       `json:"needs_approval"`
	ApproverID      *string    `json:"approver_id,omitempty"`
	ApprovalComment *string    `json:"approval_comment,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	ExecutedAt      *time.Time `json:"executed_at,omitempty"`
}

type CreateRefundRequest struct {
	Agent            string  `json:"agent"`
	OrderID          string  `json:"order_id"`
	Amount           float64 `json:"amount"`
	Reason           string  `json:"reason"`
	OrganizationSlug string  `json:"organization_slug,omitempty"`
}

type RefundDecisionRequest struct {
	Approved bool   `json:"approved"`
	Comment  string `json:"comment,omitempty"`
}

type RefundPolicyInput struct {
	Role   string  `json:"role"`
	Action string  `json:"action"`
	Amount float64 `json:"amount"`
	Agent  string  `json:"agent"`
	Order  string  `json:"order_id"`
}

type RefundPolicyResult struct {
	Allow         bool   `json:"allow"`
	NeedsApproval bool   `json:"needs_approval"`
	DenyReason    string `json:"deny_reason"`
}
