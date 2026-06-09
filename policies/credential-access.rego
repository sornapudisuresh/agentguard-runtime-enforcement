package credential

# Credential vault access (Phase 12 demo policy)
# Admin: full management. Doctor: verify/use service credentials only.

default allow = false

allow {
	input.role == "Admin"
}

allow {
	input.role == "Doctor"
	input.action == "verify"
}

allow {
	input.role == "Doctor"
	input.action == "use"
	input.credential_type == "service_credential"
}

admin_only_actions["create"]
admin_only_actions["rotate"]
admin_only_actions["deactivate"]
admin_only_actions["list"]

deny_reason := "credential_admin_only" {
	admin_only_actions[input.action]
	not input.role == "Admin"
}

deny_reason := "credential_use_denied" {
	input.action == "use"
	not allow
}

policy := "credential_admin" {
	allow
	input.role == "Admin"
}

policy := "credential_limited_use" {
	allow
	input.role == "Doctor"
}
