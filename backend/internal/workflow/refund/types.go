package refund

const (
	TaskQueue              = "refund-approval"
	WorkflowName           = "RefundApprovalWorkflow"
	SignalApprovalDecision = "approval-decision"
)

type WorkflowInput struct {
	RefundID       string  `json:"refund_id"`
	OrganizationID string  `json:"organization_id"`
	Agent          string  `json:"agent"`
	OrderID        string  `json:"order_id"`
	Amount         float64 `json:"amount"`
	Reason         string  `json:"reason"`
	NeedsApproval  bool    `json:"needs_approval"`
}

type ApprovalDecision struct {
	Approved   bool   `json:"approved"`
	ApproverID string `json:"approver_id"`
	Comment    string `json:"comment"`
}

type WorkflowResult struct {
	RefundID string `json:"refund_id"`
	Status   string `json:"status"`
}

type StatusUpdate struct {
	RefundID   string
	Status     string
	ApproverID *string
	Comment    *string
}

type ExecuteInput struct {
	RefundID string
	OrderID  string
	Amount   float64
}
