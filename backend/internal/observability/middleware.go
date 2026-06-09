package observability

import (
	"net/http"
	"time"

	"go.opentelemetry.io/otel/attribute"
)

type responseWriter struct {
	http.ResponseWriter
	status int
}

func (w *responseWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

// HTTPMetrics wraps a handler to record latency and emit trace spans.
func HTTPMetrics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		path := NormalizeMetricPath(r.URL.Path)

		ctx, span := StartSpan(r.Context(), "http.request",
			attribute.String("http.method", r.Method),
			attribute.String("http.route", path),
		)
		defer span.End()

		rec := &responseWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r.WithContext(ctx))

		RecordHTTPRequest(r.Method, r.URL.Path, rec.status, time.Since(start))
		span.SetAttributes(attribute.Int("http.status_code", rec.status))
	})
}
