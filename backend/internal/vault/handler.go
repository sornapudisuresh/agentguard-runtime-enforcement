package vault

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
	var req models.CreateCredentialRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	orgID, actorID, err := h.resolveContext(r, req.OrganizationSlug)
	if err != nil {
		h.writeError(w, err)
		return
	}

	resp, err := h.service.Create(r.Context(), req, orgID, actorID)
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.audit.RecordFromRequest(r.Context(), r, audit.Entry{
		OrganizationID: orgID,
		Action:         models.AuditActionCredentialCreated,
		Resource:       "credential:" + resp.Credential.ID,
		Decision:       "created",
	})
	httpx.JSON(w, http.StatusCreated, resp)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	orgID, _, err := h.resolveContext(r, r.URL.Query().Get("organization_slug"))
	if err != nil {
		h.writeError(w, err)
		return
	}

	items, err := h.service.List(r.Context(), orgID)
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to list credentials")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"credentials": items})
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	orgID, _, err := h.resolveContext(r, r.URL.Query().Get("organization_slug"))
	if err != nil {
		h.writeError(w, err)
		return
	}

	cred, err := h.service.Get(r.Context(), orgID, r.PathValue("id"))
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, cred)
}

func (h *Handler) Rotate(w http.ResponseWriter, r *http.Request) {
	orgID, actorID, err := h.resolveContext(r, r.URL.Query().Get("organization_slug"))
	if err != nil {
		h.writeError(w, err)
		return
	}

	var body struct {
		Metadata map[string]any `json:"metadata"`
	}
	if r.ContentLength != 0 {
		_ = httpx.DecodeJSON(r, &body)
	}

	credID := r.PathValue("id")
	resp, err := h.service.Rotate(r.Context(), orgID, credID, actorID, body.Metadata)
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.audit.RecordFromRequest(r.Context(), r, audit.Entry{
		OrganizationID: orgID,
		Action:         models.AuditActionCredentialRotated,
		Resource:       "credential:" + credID,
		Decision:       "rotated",
	})
	httpx.JSON(w, http.StatusOK, resp)
}

func (h *Handler) Deactivate(w http.ResponseWriter, r *http.Request) {
	orgID, actorID, err := h.resolveContext(r, r.URL.Query().Get("organization_slug"))
	if err != nil {
		h.writeError(w, err)
		return
	}

	var body struct {
		Metadata map[string]any `json:"metadata"`
	}
	if r.ContentLength != 0 {
		_ = httpx.DecodeJSON(r, &body)
	}

	credID := r.PathValue("id")
	cred, err := h.service.Deactivate(r.Context(), orgID, credID, actorID, body.Metadata)
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.audit.RecordFromRequest(r.Context(), r, audit.Entry{
		OrganizationID: orgID,
		Action:         models.AuditActionCredentialDeactivated,
		Resource:       "credential:" + credID,
		Decision:       "deactivated",
	})
	httpx.JSON(w, http.StatusOK, cred)
}

func (h *Handler) Use(w http.ResponseWriter, r *http.Request) {
	orgID, actorID, err := h.resolveContext(r, r.URL.Query().Get("organization_slug"))
	if err != nil {
		h.writeError(w, err)
		return
	}

	var req models.UseCredentialRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	credID := r.PathValue("id")
	cred, err := h.service.Use(r.Context(), orgID, credID, actorID, req)
	if err != nil {
		h.writeError(w, err)
		return
	}
	h.audit.RecordFromRequest(r.Context(), r, audit.Entry{
		OrganizationID: orgID,
		Action:         models.AuditActionCredentialUsed,
		Resource:       "credential:" + credID,
		Decision:       "used",
	})
	httpx.JSON(w, http.StatusOK, map[string]any{
		"message":    "usage recorded",
		"credential": cred,
	})
}

func (h *Handler) Verify(w http.ResponseWriter, r *http.Request) {
	var req models.VerifyCredentialRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	var actorID *string
	if id, ok := auth.UserIDFromContext(r.Context()); ok {
		actorID = &id
	}

	cred, err := h.service.Verify(r.Context(), req, actorID)
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"valid":      true,
		"credential": cred,
	})
}

func (h *Handler) Usage(w http.ResponseWriter, r *http.Request) {
	orgID, _, err := h.resolveContext(r, r.URL.Query().Get("organization_slug"))
	if err != nil {
		h.writeError(w, err)
		return
	}

	items, err := h.service.UsageHistory(r.Context(), orgID, r.PathValue("id"))
	if err != nil {
		h.writeError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"usage": items})
}

func (h *Handler) resolveContext(r *http.Request, slug string) (orgID string, actorID *string, err error) {
	jwtOrg := ""
	if claims, ok := auth.ClaimsFromContext(r.Context()); ok {
		jwtOrg = claims.OrganizationID
		if id, ok := auth.UserIDFromContext(r.Context()); ok {
			actorID = &id
		}
	}
	orgID, err = h.service.ResolveOrganization(r.Context(), slug, jwtOrg)
	return orgID, actorID, err
}

func (h *Handler) writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidRequest), errors.Is(err, ErrInvalidCredentialType):
		httpx.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrOrganizationRequired):
		httpx.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, ErrOrganizationNotFound):
		httpx.Error(w, http.StatusNotFound, err.Error())
	case errors.Is(err, repository.ErrCredentialNotFound):
		httpx.Error(w, http.StatusNotFound, "credential not found")
	case errors.Is(err, ErrCredentialInactive), errors.Is(err, ErrAlreadyInactive):
		httpx.Error(w, http.StatusConflict, err.Error())
	case errors.Is(err, repository.ErrDuplicateCredential):
		httpx.Error(w, http.StatusConflict, "credential already exists for this organization (use a different name or deactivate the existing one)")
	case errors.Is(err, ErrCredentialInvalid):
		httpx.Error(w, http.StatusUnauthorized, err.Error())
	default:
		httpx.Error(w, http.StatusInternalServerError, "credential operation failed")
	}
}
