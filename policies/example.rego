package agentguard.authz

default allow = false

allow {
	input.action == "read"
	input.resource.type == "public"
}

allow {
	input.action == "write"
	input.subject.role == "admin"
}
