package gateway

import (
	"context"
	"net/http"
	"strings"

	"github.com/agentguard/runtime-enforcement/backend/internal/audit"
	"github.com/agentguard/runtime-enforcement/backend/internal/auth"
	"github.com/agentguard/runtime-enforcement/backend/internal/httpx"
	"github.com/agentguard/runtime-enforcement/backend/internal/models"
	"github.com/agentguard/runtime-enforcement/backend/internal/observability"
)

// Authorize evaluates the gateway OPA policy before the request reaches a handler.
func (g *Gateway) Authorize(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		input := models.GatewayPolicyInput{
			Method: r.Method,
			Path:   normalizePath(r.URL.Path),
		}

		if token := bearerToken(r.Header.Get("Authorization")); token != "" && g.tokens != nil {
			if claims, err := g.tokens.ParseAccessToken(token); err == nil {
				ctx = context.WithValue(ctx, auth.ClaimsContextKey(), claims)
				r = r.WithContext(ctx)
				input.Authenticated = true
				input.UserID = claims.UserID
				input.Email = claims.Email
				input.Roles = claims.Roles
				input.OrganizationID = claims.OrganizationID
			}
		}

		result, err := g.opa.EvaluateGateway(ctx, input)
		if err != nil {
			observability.RecordDenied("gateway", "gateway_error", input.Path)
			httpx.Error(w, http.StatusBadGateway, "gateway policy evaluation failed")
			g.recordDenied(r, input, "deny", "gateway_error", http.StatusBadGateway)
			return
		}

		policy := result.Policy
		if policy == "" {
			policy = "gateway"
		}

		w.Header().Set(headerDecision, boolDecision(result.Allow))
		w.Header().Set(headerPolicy, policy)

		if !result.Allow {
			reason := result.DenyReason
			if reason == "" {
				reason = "access_denied"
			}
			status := http.StatusForbidden
			if !input.Authenticated && reason == "authentication_required" {
				status = http.StatusUnauthorized
			}
			observability.RecordDenied("gateway", reason, input.Path)
			httpx.Error(w, status, reason)
			g.recordDenied(r, input, "deny", policy, status)
			return
		}

		ctx = context.WithValue(ctx, decisionKey, "allow")
		ctx = context.WithValue(ctx, policyKey, policy)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (g *Gateway) recordDenied(r *http.Request, input models.GatewayPolicyInput, decision, policy string, status int) {
	if g.audit == nil {
		return
	}
	actor := input.Email
	if actor == "" {
		actor = "anonymous"
	}
	g.audit.Record(r.Context(), audit.Entry{
		OrganizationID: input.OrganizationID,
		Actor:          actor,
		Action:         models.AuditActionGatewayAccess,
		Resource:       input.Method + " " + input.Path,
		Decision:       decision,
		Policy:         policy,
	})
	_ = status
}

func normalizePath(path string) string {
	if path == "" {
		return "/"
	}
	if path != "/" && strings.HasSuffix(path, "/") {
		return strings.TrimSuffix(path, "/")
	}
	return path
}

func boolDecision(allow bool) string {
	if allow {
		return "allow"
	}
	return "deny"
}

func bearerToken(header string) string {
	if header == "" {
		return ""
	}
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return ""
	}
	return strings.TrimSpace(parts[1])
}
