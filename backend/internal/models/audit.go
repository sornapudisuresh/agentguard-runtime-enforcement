package models

import "time"

const (
	AuditActionGatewayAccess      = "gateway.access"
	AuditActionPatientView      = "patient.view"
	AuditActionRefundIssue        = "refund.issue"
	AuditActionApprovalGranted    = "approval.granted"
	AuditActionApprovalRejected   = "approval.rejected"
	AuditActionCredentialCreated  = "credential.created"
	AuditActionCredentialRotated  = "credential.rotated"
	AuditActionCredentialDeactivated = "credential.deactivated"
	AuditActionCredentialUsed     = "credential.used"
)

type AuditLog struct {
	ID             string    `json:"id"`
	OrganizationID *string   `json:"organization_id,omitempty"`
	Actor          string    `json:"actor"`
	Action         string    `json:"action"`
	Resource       string    `json:"resource"`
	Decision       *string   `json:"decision,omitempty"`
	Policy         *string   `json:"policy,omitempty"`
	RequestID      string    `json:"request_id"`
	Timestamp      time.Time `json:"timestamp"`
}

type AuditQuery struct {
	OrganizationID string
	Actor            string
	Action           string
	Resource         string
	Decision         string
	RequestID        string
	Limit            int
}
