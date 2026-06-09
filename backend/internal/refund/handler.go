package refund

import (
	"errors"
	"net/http"

	"github.com/agentguard/runtime-enforcement/backend/internal/audit"
	"github.com/agentguard/runtime-enforcement/backend/internal/auth"
	"github.com/agentguard/runtime-enforcement/backend/internal/httpx"
	"github.com/agentguard/runtime-enforcement/backend/internal/models"
	"github.com/agentguard/runtime-enforcement/backend/internal/repository"
)

type Handler struct {
	service *Service
	audit   *audit.Recorder
}

func NewHandler(service *Service, auditRecorder *audit.Recorder) *Handler {
	return &Handler{service: service, audit: auditRecorder}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req models.CreateRefundRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	orgID, err := h.orgFromRequest(r, req.OrganizationSlug)
	if err != nil {
		h.writeError(w, err)
		return
	}

	record, err := h.service.Create(r.Context(), req, orgID)
	if err != nil {
		h.writeError(w, err)
		return
	}

	httpx.JSON(w, http.StatusAccepted, record)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	record, err := h.service.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, "refund not found")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "failed to load refund")
		return
	}
	httpx.JSON(w, http.StatusOK, record)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	orgID, err := h.orgFromRequest(r, r.URL.Query().Get("organization_slug"))
	if err != nil {
		h.writeError(w, err)
		return
	}

	items, err := h.service.List(r.Context(), orgID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to list refunds")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"refunds": items})
}

func (h *Handler) Decide(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	var req models.RefundDecisionRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	approverID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "approver authentication required")
		return
	}

	orgID := ""
	if claims, ok := auth.ClaimsFromContext(r.Context()); ok {
		orgID = claims.OrganizationID
	}

	record, err := h.service.Decide(r.Context(), id, req, approverID)
	if err != nil {
		h.writeError(w, err)
		return
	}

	action := models.AuditActionApprovalGranted
	if !req.Approved {
		action = models.AuditActionApprovalRejected
	}
	h.audit.RecordFromRequest(r.Context(), r, audit.Entry{
		OrganizationID: orgID,
		Action:         action,
		Resource:       "refund:" + id,
		Decision:       record.Status,
		Policy:         "refund",
	})

	httpx.JSON(w, http.StatusOK, map[string]any{
		"message": "decision submitted",
		"refund":  record,
	})
}

func (h *Handler) orgFromRequest(r *http.Request, slug string) (string, error) {
	jwtOrg := ""
	if claims, ok := auth.ClaimsFromContext(r.Context()); ok {
		jwtOrg = claims.OrganizationID
	}
	return h.service.ResolveOrganization(r.Context(), slug, jwtOrg)
}

func (h *Handler) writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidRequest):
		httpx.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrOrganizationRequired):
		httpx.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrOrganizationNotFound):
		httpx.Error(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrPolicyDenied):
		httpx.Error(w, http.StatusForbidden, err.Error())
	case errors.Is(err, ErrNotPending), errors.Is(err, ErrAlreadyDecided):
		httpx.Error(w, http.StatusConflict, err.Error())
	default:
		if errors.Is(err, repository.ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, "refund not found")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "refund request failed")
	}
}
