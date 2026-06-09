package gateway

import (
	"net/http"

	"github.com/agentguard/runtime-enforcement/backend/internal/audit"
	"github.com/agentguard/runtime-enforcement/backend/internal/auth"
	"github.com/agentguard/runtime-enforcement/backend/internal/opa"
)

const (
	headerRequestID = "X-Request-ID"
	headerTraceID   = "X-Trace-ID"
	headerGateway   = "X-Gateway"
	headerDecision  = "X-Gateway-Decision"
	headerPolicy    = "X-Gateway-Policy"
)

type contextKey string

const (
	traceIDKey  contextKey = "trace_id"
	decisionKey contextKey = "gateway_decision"
	policyKey   contextKey = "gateway_policy"
)

// Gateway is the enforcement API gateway: Trace → Authorize (OPA) → Audit → handler.
type Gateway struct {
	opa    *opa.Client
	audit  *audit.Recorder
	tokens *auth.TokenManager
}

func New(opaClient *opa.Client, auditRecorder *audit.Recorder, tokens *auth.TokenManager) *Gateway {
	return &Gateway{opa: opaClient, audit: auditRecorder, tokens: tokens}
}

func (g *Gateway) Handler(next http.Handler) http.Handler {
	return g.Trace(g.Authorize(g.Audit(next)))
}

func TraceIDFromContext(ctx interface{ Value(any) any }) string {
	if id, ok := ctx.Value(traceIDKey).(string); ok {
		return id
	}
	return ""
}

func DecisionFromContext(ctx interface{ Value(any) any }) string {
	if d, ok := ctx.Value(decisionKey).(string); ok {
		return d
	}
	return ""
}
