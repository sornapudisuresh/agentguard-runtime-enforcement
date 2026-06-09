package refund

default allow = false
default needs_approval = false

allow {
	input.role == "ai-agent"
	input.action == "request_refund"
}

needs_approval {
	allow
	input.amount > 100
}

deny_reason := "invalid_role" {
	input.action == "request_refund"
	not allow
}

deny_reason := "amount_invalid" {
	input.action == "request_refund"
	input.amount <= 0
}
