package gateway

import (
	"bufio"
	"fmt"
	"net"
	"net/http"

	"github.com/agentguard/runtime-enforcement/backend/internal/audit"
	"github.com/agentguard/runtime-enforcement/backend/internal/models"
)

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	if h, ok := r.ResponseWriter.(http.Hijacker); ok {
		return h.Hijack()
	}
	return nil, nil, fmt.Errorf("response writer does not support hijacking")
}

func (r *statusRecorder) Flush() {
	if f, ok := r.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Audit records every gateway request after the handler completes.
func (g *Gateway) Audit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)

		decision := DecisionFromContext(r.Context())
		if decision == "" {
			decision = "allow"
		}
		policy, _ := r.Context().Value(policyKey).(string)
		if policy == "" {
			policy = "gateway"
		}

		if g.audit != nil {
			orgID, _ := orgFromRequest(r)
			g.audit.Record(r.Context(), audit.Entry{
				OrganizationID: orgID,
				Actor:          audit.ActorFromContext(r),
				Action:         models.AuditActionGatewayAccess,
				Resource:       r.Method + " " + normalizePath(r.URL.Path),
				Decision:       fmt.Sprintf("%s:%d", decision, rec.status),
				Policy:         policy,
			})
		}
	})
}

func orgFromRequest(r *http.Request) (string, bool) {
	orgID, ok := audit.ActorOrgFromContext(r)
	return orgID, ok
}
