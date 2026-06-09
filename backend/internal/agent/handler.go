package agent

import (
	"errors"
	"net/http"

	"github.com/agentguard/runtime-enforcement/backend/internal/audit"
	"github.com/agentguard/runtime-enforcement/backend/internal/auth"
	"github.com/agentguard/runtime-enforcement/backend/internal/httpx"
	"github.com/agentguard/runtime-enforcement/backend/internal/models"
	refundsvc "github.com/agentguard/runtime-enforcement/backend/internal/refund"
)

type Handler struct {
	service *Service
	audit   *audit.Recorder
}

func NewHandler(service *Service, auditRecorder *audit.Recorder) *Handler {
	return &Handler{service: service, audit: auditRecorder}
}

func (h *Handler) Execute(w http.ResponseWriter, r *http.Request) {
	var req models.AgentExecuteRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	jwtOrg := ""
	var jwtRoles []string
	if claims, ok := auth.ClaimsFromContext(r.Context()); ok {
		jwtOrg = claims.OrganizationID
		jwtRoles = claims.Roles
	}

	orgID, err := h.service.ResolveOrganization(r.Context(), req.OrganizationSlug, jwtOrg)
	if err != nil {
		h.writeError(w, err)
		return
	}

	resp, err := h.service.Execute(r.Context(), req, orgID, jwtRoles)
	if err != nil {
		h.writeError(w, err)
		return
	}

	resource := "order:" + req.OrderID
	if resp.RefundID != "" {
		resource = "refund:" + resp.RefundID
	}
	decision := resp.Decision
	if decision == "" {
		decision = resp.Status
	}
	h.audit.RecordFromRequest(r.Context(), r, audit.Entry{
		OrganizationID: orgID,
		Actor:          req.Agent,
		Action:         models.AuditActionRefundIssue,
		Resource:       resource,
		Decision:       decision,
		Policy:         resp.Policy,
	})

	if resp.Status == "denied" {
		httpx.JSON(w, http.StatusForbidden, resp)
		return
	}

	status := http.StatusOK
	if resp.Status == "pending_approval" {
		status = http.StatusAccepted
	}
	httpx.JSON(w, status, resp)
}

func (h *Handler) writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidRequest):
		httpx.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrOrganizationRequired):
		httpx.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrUnauthorizedAgent):
		httpx.Error(w, http.StatusForbidden, err.Error())
	case errors.Is(err, ErrUnsupportedTool):
		httpx.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, refundsvc.ErrPolicyDenied):
		httpx.Error(w, http.StatusForbidden, err.Error())
	default:
		if errors.Is(err, refundsvc.ErrOrganizationNotFound) {
			httpx.Error(w, http.StatusNotFound, err.Error())
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "agent execution failed")
	}
}
