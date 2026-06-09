package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"

	"github.com/agentguard/runtime-enforcement/backend/internal/agent"
	"github.com/agentguard/runtime-enforcement/backend/internal/audit"
	"github.com/agentguard/runtime-enforcement/backend/internal/auth"
	"github.com/agentguard/runtime-enforcement/backend/internal/authorization"
	"github.com/agentguard/runtime-enforcement/backend/internal/config"
	"github.com/agentguard/runtime-enforcement/backend/internal/gateway"
	"github.com/agentguard/runtime-enforcement/backend/internal/httpx"
	"github.com/agentguard/runtime-enforcement/backend/internal/observability"
	"github.com/agentguard/runtime-enforcement/backend/internal/opa"
	"github.com/agentguard/runtime-enforcement/backend/internal/refund"
	"github.com/agentguard/runtime-enforcement/backend/internal/repository"
	"github.com/agentguard/runtime-enforcement/backend/internal/temporal"
	"github.com/agentguard/runtime-enforcement/backend/internal/vault"
	"github.com/jackc/pgx/v5/pgxpool"
)

type healthResponse struct {
	Status   string            `json:"status"`
	Services map[string]string `json:"services"`
}

func main() {
	cfg := config.Load()

	ctx := context.Background()
	otelShutdown, err := observability.Init(ctx, cfg)
	if err != nil {
		log.Fatalf("observability: %v", err)
	}
	defer func() {
		_ = otelShutdown(context.Background())
	}()

	pool, err := pgxpool.New(ctx, cfg.PostgresDSN)
	if err != nil {
		log.Fatalf("postgres: %v", err)
	}
	defer pool.Close()

	authRepo := repository.NewAuthRepository(pool)
	refundRepo := repository.NewRefundRepository(pool)
	credentialRepo := repository.NewCredentialRepository(pool)
	auditRepo := repository.NewAuditRepository(pool)
	auditRecorder := audit.NewRecorder(auditRepo)
	auditService := audit.NewService(auditRepo)
	auditHandler := audit.NewHandler(auditService)

	tokenManager := auth.NewTokenManager(cfg)
	authService := auth.NewService(authRepo, tokenManager)
	authHandler := auth.NewHandler(authService, tokenManager)

	opaClient := opa.NewClient(cfg.OPAURL)
	gw := gateway.New(opaClient, auditRecorder, tokenManager)
	authzService := authorization.NewService(authRepo, opaClient)
	authzHandler := authorization.NewHandler(authzService, authRepo, auditRecorder)

	temporalClient, err := temporal.NewClient(cfg)
	if err != nil {
		log.Fatalf("temporal client: %v", err)
	}
	defer temporalClient.Close()

	temporal.StartWorker(temporalClient, cfg, refundRepo)

	refundService := refund.NewService(refundRepo, authRepo, opaClient, temporalClient, cfg.TemporalTaskQueue)
	refundHandler := refund.NewHandler(refundService, auditRecorder)
	agentService := agent.NewService(refundService, authRepo, opaClient)
	agentHandler := agent.NewHandler(agentService, auditRecorder)

	vaultCrypto, err := vault.NewCrypto(cfg.VaultEncryptionKey)
	if err != nil {
		log.Fatalf("vault crypto: %v", err)
	}
	vaultService := vault.NewService(credentialRepo, authRepo, vaultCrypto)
	vaultHandler := vault.NewHandler(vaultService, auditRecorder)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		writeHealth(w, r, cfg, pool)
	})

	mux.Handle("GET /metrics", observability.MetricsHandler())

	mux.HandleFunc("GET /", func(w http.ResponseWriter, _ *http.Request) {
		httpx.JSON(w, http.StatusOK, map[string]string{
			"service":        "agentguard-backend",
			"version":        "1.0.0",
			"gateway":        "enabled",
			"observability":  "enabled",
		})
	})

	mux.HandleFunc("POST /authorize", authzHandler.Authorize)
	mux.HandleFunc("POST /api/v1/authorize", authzHandler.Authorize)

	mux.HandleFunc("POST /api/v1/auth/signup", authHandler.Signup)
	mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)
	mux.HandleFunc("POST /api/v1/auth/refresh", authHandler.Refresh)
	mux.HandleFunc("GET /api/v1/auth/me", authHandler.Me)

	mux.HandleFunc("GET /api/v1/admin/ping", adminPing)

	mux.HandleFunc("POST /api/v1/refunds", refundHandler.Create)
	mux.HandleFunc("GET /api/v1/refunds", refundHandler.List)
	mux.HandleFunc("GET /api/v1/refunds/{id}", refundHandler.Get)
	mux.HandleFunc("POST /api/v1/refunds/{id}/decide", refundHandler.Decide)

	mux.HandleFunc("POST /agent/execute", agentHandler.Execute)
	mux.HandleFunc("POST /api/v1/agent/execute", agentHandler.Execute)

	mux.HandleFunc("POST /api/v1/credentials", vaultHandler.Create)
	mux.HandleFunc("GET /api/v1/credentials", vaultHandler.List)
	mux.HandleFunc("GET /api/v1/credentials/{id}", vaultHandler.Get)
	mux.HandleFunc("POST /api/v1/credentials/{id}/rotate", vaultHandler.Rotate)
	mux.HandleFunc("POST /api/v1/credentials/{id}/deactivate", vaultHandler.Deactivate)
	mux.HandleFunc("POST /api/v1/credentials/{id}/use", vaultHandler.Use)
	mux.HandleFunc("GET /api/v1/credentials/{id}/usage", vaultHandler.Usage)
	mux.HandleFunc("POST /api/v1/credentials/verify", vaultHandler.Verify)

	mux.HandleFunc("GET /api/v1/audit/logs", auditHandler.List)
	mux.HandleFunc("GET /api/v1/audit/logs/{id}", auditHandler.Get)

	addr := fmt.Sprintf("0.0.0.0:%s", cfg.Port)
	log.Printf("backend listening on %s (gateway + observability enabled)", addr)

	// Liveness probe bypasses the enforcement gateway (Docker healthcheck must not
	// depend on OPA/Temporal readiness — see /health for full dependency status).
	root := http.NewServeMux()
	root.HandleFunc("GET /health/live", liveHealth)
	root.Handle("/", httpx.CORS(cfg.CORSAllowedOrigins, observability.HTTPMetrics(gw.Handler(mux))))

	if err := http.ListenAndServe(addr, root); err != nil {
		log.Fatal(err)
	}
}

func liveHealth(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "alive"})
}

func adminPing(w http.ResponseWriter, r *http.Request) {
	roles, _ := auth.RolesFromContext(r.Context())
	httpx.JSON(w, http.StatusOK, map[string]any{
		"message": "admin access granted",
		"roles":   roles,
	})
}

func writeHealth(w http.ResponseWriter, r *http.Request, cfg config.Config, pool *pgxpool.Pool) {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	services := map[string]string{
		"postgres": "ok",
		"opa":      checkHTTP(ctx, cfg.OPAURL+"/health?plugins"),
		"temporal": checkTCP(ctx, cfg.TemporalHost),
	}

	if err := pool.Ping(ctx); err != nil {
		services["postgres"] = err.Error()
	}

	status := http.StatusOK
	for _, v := range services {
		if v != "ok" {
			status = http.StatusServiceUnavailable
			break
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(healthResponse{
		Status:   http.StatusText(status),
		Services: services,
	})
}

func checkHTTP(ctx context.Context, url string) string {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err.Error()
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err.Error()
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Sprintf("status %d", resp.StatusCode)
	}
	return "ok"
}

func checkTCP(ctx context.Context, addr string) string {
	d := net.Dialer{Timeout: 3 * time.Second}
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return err.Error()
	}
	_ = conn.Close()
	return "ok"
}
