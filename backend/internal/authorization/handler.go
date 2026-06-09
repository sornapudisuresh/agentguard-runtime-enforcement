package authorization

import (
	"errors"
	"net/http"
	"strings"

	"github.com/agentguard/runtime-enforcement/backend/internal/audit"
	"github.com/agentguard/runtime-enforcement/backend/internal/auth"
	"github.com/agentguard/runtime-enforcement/backend/internal/httpx"
	"github.com/agentguard/runtime-enforcement/backend/internal/models"
	"github.com/agentguard/runtime-enforcement/backend/internal/repository"
)

type Handler struct {
	service *Service
	repo    *repository.AuthRepository
	audit   *audit.Recorder
}

func NewHandler(service *Service, repo *repository.AuthRepository, auditRecorder *audit.Recorder) *Handler {
	return &Handler{service: service, repo: repo, audit: auditRecorder}
}

func (h *Handler) Authorize(w http.ResponseWriter, r *http.Request) {
	var req models.AuthorizeRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	orgID, err := h.resolveOrganization(r, req.OrganizationSlug)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			httpx.Error(w, http.StatusBadRequest, "organization not found")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "failed to resolve organization")
		return
	}

	resp, err := h.service.Authorize(r.Context(), req, orgID)
	if err != nil {
		if errors.Is(err, ErrInvalidRequest) {
			httpx.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		httpx.Error(w, http.StatusBadGateway, "policy evaluation failed")
		return
	}

	entry := audit.Entry{
		OrganizationID: orgID,
		Actor:          req.User,
		Action:         auditActionForAuthorize(req.Action, req.Resource),
		Resource:       req.Resource,
	}
	switch v := resp.(type) {
	case models.AuthorizeAllowResponse:
		entry.Decision = v.Decision
		entry.Policy = v.Policy
	case models.AuthorizeDenyResponse:
		entry.Decision = v.Decision
		entry.Policy = v.Reason
	}
	h.audit.RecordFromRequest(r.Context(), r, entry)

	httpx.JSON(w, http.StatusOK, resp)
}

func auditActionForAuthorize(action, resource string) string {
	a := strings.ToLower(strings.TrimSpace(action))
	r := strings.ToLower(strings.TrimSpace(resource))
	if strings.Contains(a, "view") && strings.Contains(r, "patient") {
		return models.AuditActionPatientView
	}
	return "authorize." + a
}

func (h *Handler) resolveOrganization(r *http.Request, slug string) (string, error) {
	if claims, ok := auth.ClaimsFromContext(r.Context()); ok {
		return claims.OrganizationID, nil
	}

	if slug == "" {
		return "", nil
	}

	return h.repo.GetOrganizationIDBySlug(r.Context(), slug)
}
