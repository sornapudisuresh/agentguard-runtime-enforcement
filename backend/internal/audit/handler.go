package audit

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/agentguard/runtime-enforcement/backend/internal/auth"
	"github.com/agentguard/runtime-enforcement/backend/internal/httpx"
	"github.com/agentguard/runtime-enforcement/backend/internal/models"
	"github.com/agentguard/runtime-enforcement/backend/internal/repository"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	orgID := ""
	if claims, ok := auth.ClaimsFromContext(r.Context()); ok {
		orgID = claims.OrganizationID
	}
	if orgID == "" {
		httpx.Error(w, http.StatusUnauthorized, "organization context required")
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))

	items, err := h.service.List(r.Context(), models.AuditQuery{
		OrganizationID: orgID,
		Actor:            r.URL.Query().Get("actor"),
		Action:           r.URL.Query().Get("action"),
		Resource:         r.URL.Query().Get("resource"),
		Decision:         r.URL.Query().Get("decision"),
		RequestID:        r.URL.Query().Get("request_id"),
		Limit:            limit,
	})
	if err != nil {
		httpx.Error(w, http.StatusInternalServerError, "failed to load audit logs")
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"audit_logs": items})
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	item, err := h.service.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, "audit entry not found")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "failed to load audit entry")
		return
	}
	httpx.JSON(w, http.StatusOK, item)
}
