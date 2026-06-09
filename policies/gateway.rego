package gateway

default allow = false

# --- Public infrastructure ---

allow {
	input.method == "GET"
	input.path == "/health"
}

allow {
	input.method == "GET"
	input.path == "/metrics"
}

allow {
	input.method == "GET"
	input.path == "/"
}

# --- Auth bootstrap (no JWT) ---

allow {
	input.method == "POST"
	input.path == "/api/v1/auth/signup"
}

allow {
	input.method == "POST"
	input.path == "/api/v1/auth/login"
}

allow {
	input.method == "POST"
	input.path == "/api/v1/auth/refresh"
}

# --- Policy evaluation API ---

allow {
	input.method == "POST"
	input.path == "/authorize"
}

allow {
	input.method == "POST"
	input.path == "/api/v1/authorize"
}

# --- Agent runtime (service or org-scoped) ---

allow {
	input.method == "POST"
	input.path == "/agent/execute"
}

allow {
	input.method == "POST"
	input.path == "/api/v1/agent/execute"
}

# --- Refunds (org slug or JWT) ---

allow {
	input.method == "POST"
	input.path == "/api/v1/refunds"
}

allow {
	input.method == "GET"
	input.path == "/api/v1/refunds"
}

allow {
	input.method == "GET"
	glob.match("/api/v1/refunds/*", ["/"], input.path)
	not glob.match("/api/v1/refunds/*/decide", ["/"], input.path)
}

# --- Authenticated routes ---

allow {
	input.authenticated
	input.method == "GET"
	input.path == "/api/v1/auth/me"
}

allow {
	input.authenticated
	input.method == "GET"
	input.path == "/api/v1/admin/ping"
	has_role("Admin")
}

allow {
	input.authenticated
	input.method == "POST"
	glob.match("/api/v1/refunds/*/decide", ["/"], input.path)
	has_role("Approver")
}

allow {
	input.authenticated
	input.method == "POST"
	input.path == "/api/v1/credentials/verify"
}

allow {
	input.authenticated
	startswith(input.path, "/api/v1/credentials")
	input.path != "/api/v1/credentials/verify"
	has_role("Admin")
}

allow {
	input.authenticated
	startswith(input.path, "/api/v1/audit/logs")
	has_any_role(["Admin", "Support"])
}

has_role(r) {
	r == input.roles[_]
}

has_any_role(allowed) {
	has_role(allowed[_])
}

policy := "gateway_public" {
	allow
	not input.authenticated
}

policy := "gateway_authenticated" {
	allow
	input.authenticated
}

deny_reason := "authentication_required" {
	not allow
	not input.authenticated
	requires_authentication
}

deny_reason := "insufficient_permissions" {
	not allow
	input.authenticated
}

requires_authentication {
	input.path == "/api/v1/auth/me"
}

requires_authentication {
	input.path == "/api/v1/admin/ping"
}

requires_authentication {
	glob.match("/api/v1/refunds/*/decide", ["/"], input.path)
}

requires_authentication {
	startswith(input.path, "/api/v1/credentials")
}

requires_authentication {
	startswith(input.path, "/api/v1/audit/logs")
}
