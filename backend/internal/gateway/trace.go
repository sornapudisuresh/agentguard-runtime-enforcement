package gateway

import (
	"context"
	"net/http"

	"github.com/agentguard/runtime-enforcement/backend/internal/audit"
	"github.com/google/uuid"
)

// Trace assigns correlation IDs.
func (g *Gateway) Trace(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestID := r.Header.Get(headerRequestID)
		if requestID == "" {
			requestID = uuid.New().String()
		}
		traceID := r.Header.Get(headerTraceID)
		if traceID == "" {
			traceID = uuid.New().String()
		}

		w.Header().Set(headerRequestID, requestID)
		w.Header().Set(headerTraceID, traceID)
		w.Header().Set(headerGateway, "agentguard")

		ctx := r.Context()
		ctx = context.WithValue(ctx, audit.RequestIDContextKey(), requestID)
		ctx = context.WithValue(ctx, traceIDKey, traceID)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
