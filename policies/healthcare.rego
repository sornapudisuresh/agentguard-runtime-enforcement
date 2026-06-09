package authorization

default allow = false

allow {
	input.role == "doctor"
	input.action == "view_patient"
	input.context.assigned == true
	input.context.consent == true
}

policy := "patient_access" {
	allow
	input.action == "view_patient"
}

deny_reason := "consent_missing" {
	input.role == "doctor"
	input.action == "view_patient"
	not allow
	input.context.assigned == true
	not input.context.consent
}

deny_reason := "not_assigned" {
	input.role == "doctor"
	input.action == "view_patient"
	not allow
	not input.context.assigned
}

deny_reason := "invalid_role" {
	input.action == "view_patient"
	not allow
	input.role != "doctor"
}
