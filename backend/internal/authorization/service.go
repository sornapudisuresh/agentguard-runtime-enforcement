package authorization

import (
	"context"
	"errors"
	"strings"

	"github.com/agentguard/runtime-enforcement/backend/internal/models"
	"github.com/agentguard/runtime-enforcement/backend/internal/opa"
	"github.com/agentguard/runtime-enforcement/backend/internal/repository"
)

type Service struct {
	repo *repository.AuthRepository
	opa  *opa.Client
}

func NewService(repo *repository.AuthRepository, opaClient *opa.Client) *Service {
	return &Service{repo: repo, opa: opaClient}
}

func (s *Service) Authorize(ctx context.Context, req models.AuthorizeRequest, orgID string) (any, error) {
	req.User = strings.TrimSpace(req.User)
	req.Action = strings.TrimSpace(req.Action)
	req.Resource = strings.TrimSpace(req.Resource)

	if req.User == "" || req.Action == "" || req.Resource == "" {
		return nil, ErrInvalidRequest
	}
	if req.Context == nil {
		req.Context = map[string]any{}
	}

	role := roleFromContext(req.Context)
	roles := []string{}

	if orgID != "" {
		user, err := s.repo.FindUserByIdentifier(ctx, orgID, req.User)
		if err == nil {
			roles = user.Roles
			role = repository.PrimaryRoleForPolicy(user.Roles, req.Action)
		} else if !errors.Is(err, repository.ErrNotFound) {
			return nil, err
		}
	}

	if role == "" {
		role = inferRoleFromUserID(req.User)
	}

	opaInput := models.OPAInput{
		User:           req.User,
		Role:           role,
		Roles:          normalizeRoles(roles),
		Action:         req.Action,
		Resource:       req.Resource,
		Context:        req.Context,
		OrganizationID: orgID,
	}

	result, err := s.opa.Evaluate(ctx, opaInput)
	if err != nil {
		return nil, err
	}

	if result.Allow {
		policy := result.Policy
		if policy == "" {
			policy = "default"
		}
		return models.AuthorizeAllowResponse{
			Decision: "allow",
			Policy:   policy,
		}, nil
	}

	reason := result.DenyReason
	if reason == "" {
		reason = "access_denied"
	}

	return models.AuthorizeDenyResponse{
		Decision: "deny",
		Reason:   reason,
	}, nil
}

func roleFromContext(ctx map[string]any) string {
	raw, ok := ctx["role"]
	if !ok {
		return ""
	}
	role, ok := raw.(string)
	if !ok {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(role))
}

func inferRoleFromUserID(user string) string {
	user = strings.ToLower(strings.TrimSpace(user))
	if strings.HasPrefix(user, "doctor") {
		return "doctor"
	}
	if strings.HasPrefix(user, "admin") {
		return "admin"
	}
	return user
}

func normalizeRoles(roles []string) []string {
	out := make([]string, 0, len(roles))
	for _, role := range roles {
		out = append(out, repository.NormalizeRoleForPolicy(role))
	}
	return out
}
