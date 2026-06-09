package auth

import (
	"errors"
	"net/http"

	"github.com/agentguard/runtime-enforcement/backend/internal/httpx"
	"github.com/agentguard/runtime-enforcement/backend/internal/repository"
)

type Handler struct {
	service *Service
	tokens  *TokenManager
}

func NewHandler(service *Service, tokens *TokenManager) *Handler {
	return &Handler{service: service, tokens: tokens}
}

func (h *Handler) Signup(w http.ResponseWriter, r *http.Request) {
	var input SignupInput
	if err := httpx.DecodeJSON(r, &input); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	resp, err := h.service.Signup(r.Context(), input)
	if err != nil {
		h.writeAuthError(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, resp)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var input LoginInput
	if err := httpx.DecodeJSON(r, &input); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	resp, err := h.service.Login(r.Context(), input)
	if err != nil {
		h.writeAuthError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, resp)
}

func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	var input RefreshInput
	if err := httpx.DecodeJSON(r, &input); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	resp, err := h.service.Refresh(r.Context(), input.RefreshToken)
	if err != nil {
		h.writeAuthError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, resp)
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	user, err := h.service.Me(r.Context(), userID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			httpx.Error(w, http.StatusNotFound, "user not found")
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "failed to load user")
		return
	}

	roles, _ := RolesFromContext(r.Context())
	httpx.JSON(w, http.StatusOK, map[string]any{
		"user":          user,
		"token_roles":   roles,
		"organization":  user.OrganizationID,
	})
}

func (h *Handler) writeAuthError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidCredentials):
		httpx.Error(w, http.StatusUnauthorized, "invalid credentials")
	case errors.Is(err, ErrInvalidToken):
		httpx.Error(w, http.StatusUnauthorized, "invalid or expired refresh token")
	case errors.Is(err, repository.ErrDuplicateUser):
		httpx.Error(w, http.StatusConflict, "user already exists in this organization")
	case errors.Is(err, ErrOrganizationExists):
		httpx.Error(w, http.StatusConflict, "organization already exists")
	case errors.Is(err, repository.ErrInvalidRole):
		httpx.Error(w, http.StatusBadRequest, "invalid role")
	default:
		if err.Error() == "organization_name and organization_slug are required" ||
			err.Error() == "email is required" ||
			err.Error() == "password must be at least 8 characters" {
			httpx.Error(w, http.StatusBadRequest, err.Error())
			return
		}
		httpx.Error(w, http.StatusInternalServerError, "authentication failed")
	}
}
