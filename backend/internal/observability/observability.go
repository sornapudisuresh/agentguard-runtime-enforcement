package observability

import (
	"context"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"time"

	"github.com/agentguard/runtime-enforcement/backend/internal/config"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var (
	tracer trace.Tracer

	policyDecisions = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "agentguard_policy_decisions_total",
		Help: "Total policy evaluation decisions by engine, policy, and outcome.",
	}, []string{"engine", "policy", "decision"})

	httpDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "agentguard_http_request_duration_seconds",
		Help:    "HTTP request latency in seconds.",
		Buckets: prometheus.DefBuckets,
	}, []string{"method", "path", "status"})

	workflowExecutions = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "agentguard_workflow_executions_total",
		Help: "Temporal workflow activity executions.",
	}, []string{"workflow", "activity", "status"})

	approvalDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "agentguard_approval_duration_seconds",
		Help:    "Time from refund request creation to approver decision.",
		Buckets: []float64{1, 5, 15, 30, 60, 120, 300, 600, 1800, 3600},
	}, []string{"outcome"})

	deniedRequests = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "agentguard_denied_requests_total",
		Help: "Requests denied by gateway or policy engines.",
	}, []string{"layer", "reason", "path"})

	uuidSegment = regexp.MustCompile(`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`)
)

func Init(ctx context.Context, cfg config.Config) (func(context.Context) error, error) {
	tracer = otel.Tracer("agentguard-backend")

	if !cfg.OTELEnabled {
		log.Println("observability: OpenTelemetry tracing disabled")
		return func(context.Context) error { return nil }, nil
	}

	conn, err := grpc.NewClient(cfg.OTELExporterEndpoint,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}

	exporter, err := otlptracegrpc.New(ctx, otlptracegrpc.WithGRPCConn(conn))
	if err != nil {
		_ = conn.Close()
		return nil, err
	}

	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceName(cfg.OTELServiceName),
		),
	)
	if err != nil {
		return nil, err
	}

	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(res),
	)
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	log.Printf("observability: OpenTelemetry tracing → %s", cfg.OTELExporterEndpoint)

	return func(ctx context.Context) error {
		err := tp.Shutdown(ctx)
		_ = conn.Close()
		return err
	}, nil
}

func MetricsHandler() http.Handler {
	return promhttp.Handler()
}

func Tracer() trace.Tracer {
	if tracer != nil {
		return tracer
	}
	return otel.Tracer("agentguard-backend")
}

func StartSpan(ctx context.Context, name string, attrs ...attribute.KeyValue) (context.Context, trace.Span) {
	return Tracer().Start(ctx, name, trace.WithAttributes(attrs...))
}

func RecordPolicyDecision(engine, policy, decision string) {
	if policy == "" {
		policy = "unknown"
	}
	if decision == "" {
		decision = "unknown"
	}
	policyDecisions.WithLabelValues(engine, policy, decision).Inc()
}

func RecordHTTPRequest(method, path string, status int, duration time.Duration) {
	httpDuration.WithLabelValues(method, NormalizeMetricPath(path), statusCodeLabel(status)).Observe(duration.Seconds())
}

func RecordWorkflowExecution(workflow, activity, status string) {
	workflowExecutions.WithLabelValues(workflow, activity, status).Inc()
}

func RecordApprovalDuration(outcome string, duration time.Duration) {
	if outcome == "" {
		outcome = "unknown"
	}
	approvalDuration.WithLabelValues(outcome).Observe(duration.Seconds())
}

func RecordDenied(layer, reason, path string) {
	if reason == "" {
		reason = "unknown"
	}
	deniedRequests.WithLabelValues(layer, reason, NormalizeMetricPath(path)).Inc()
}

func NormalizeMetricPath(path string) string {
	if path == "" {
		return "/"
	}
	path = uuidSegment.ReplaceAllString(path, ":id")
	return path
}

func statusCodeLabel(code int) string {
	if code == 0 {
		return "200"
	}
	return strconv.Itoa(code)
}
