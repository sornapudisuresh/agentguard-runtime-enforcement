package audit

import (
	"context"
	"net/http"

	"github.com/agentguard/runtime-enforcement/backend/internal/auth"
	"github.com/agentguard/runtime-enforcement/backend/internal/models"
	"github.com/agentguard/runtime-enforcement/backend/internal/repository"
	"github.com/google/uuid"
)

type contextKey string

const requestIDKey contextKey = "request_id"

func RequestIDContextKey() contextKey {
	return requestIDKey
}

type Recorder struct {
	repo *repository.AuditRepository
}

func NewRecorder(repo *repository.AuditRepository) *Recorder {
	return &Recorder{repo: repo}
}

type Entry struct {
	OrganizationID string
	Actor          string
	Action         string
	Resource       string
	Decision       string
	Policy         string
}

func (r *Recorder) Record(ctx context.Context, entry Entry) {
	if r == nil || r.repo == nil {
		return
	}
	var orgID *string
	if entry.OrganizationID != "" {
		orgID = &entry.OrganizationID
	}
	var decision, policy *string
	if entry.Decision != "" {
		decision = &entry.Decision
	}
	if entry.Policy != "" {
		policy = &entry.Policy
	}
	_, _ = r.repo.Insert(ctx, repository.InsertAuditParams{
		OrganizationID: orgID,
		Actor:          entry.Actor,
		Action:         entry.Action,
		Resource:       entry.Resource,
		Decision:       decision,
		Policy:         policy,
		RequestID:      RequestIDFromContext(ctx),
	})
}

func (r *Recorder) RecordFromRequest(ctx context.Context, rctx *http.Request, entry Entry) {
	if entry.Actor == "" {
		entry.Actor = ActorFromContext(rctx)
	}
	r.Record(ctx, entry)
}

func RequestIDMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Request-ID")
		if id == "" {
			id = uuid.New().String()
		}
		w.Header().Set("X-Request-ID", id)
		ctx := context.WithValue(r.Context(), requestIDKey, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func RequestIDFromContext(ctx context.Context) string {
	if id, ok := ctx.Value(requestIDKey).(string); ok && id != "" {
		return id
	}
	return "unknown"
}

func ActorFromContext(r *http.Request) string {
	if claims, ok := auth.ClaimsFromContext(r.Context()); ok {
		if claims.Email != "" {
			return claims.Email
		}
		return claims.UserID
	}
	return "anonymous"
}

func ActorOrgFromContext(r *http.Request) (string, bool) {
	if claims, ok := auth.ClaimsFromContext(r.Context()); ok {
		return claims.OrganizationID, true
	}
	return "", false
}

func OptionalString(orgID string) *string {
	if orgID == "" {
		return nil
	}
	return &orgID
}

type Service struct {
	repo *repository.AuditRepository
}

func NewService(repo *repository.AuditRepository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, q models.AuditQuery) ([]models.AuditLog, error) {
	return s.repo.List(ctx, q)
}

func (s *Service) Get(ctx context.Context, id string) (models.AuditLog, error) {
	return s.repo.GetByID(ctx, id)
}
