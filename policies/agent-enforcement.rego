package authorization

# Agent runtime enforcement (Phase 4)
# Auto-execute issue_refund up to $500; above requires human approval.

allow {
	input.tool == "issue_refund"
	input.amount <= 500
}

needs_approval {
	input.tool == "issue_refund"
	input.amount > 500
}

deny_reason := "tool_not_allowed" {
	input.tool != ""
	input.tool != "issue_refund"
}

deny_reason := "amount_invalid" {
	input.tool == "issue_refund"
	input.amount <= 0
}

policy := "agent_auto_refund" {
	allow
	input.tool == "issue_refund"
}

policy := "agent_refund_approval" {
	needs_approval
}
