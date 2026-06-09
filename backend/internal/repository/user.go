package repository

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
)

type UserIdentity struct {
	ID             string
	OrganizationID string
	Email          string
	Roles          []string
}

func (r *AuthRepository) FindUserByIdentifier(ctx context.Context, orgID, identifier string) (UserIdentity, error) {
	identifier = strings.TrimSpace(strings.ToLower(identifier))
	if identifier == "" {
		return UserIdentity{}, ErrNotFound
	}

	var user UserIdentity
	err := r.pool.QueryRow(ctx, `
		SELECT u.id, u.organization_id, u.email
		FROM app.users u
		WHERE u.organization_id = $1
		  AND (
		    lower(u.email) = $2
		    OR split_part(lower(u.email), '@', 1) = $2
		  )
	`, orgID, identifier).Scan(&user.ID, &user.OrganizationID, &user.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		return UserIdentity{}, ErrNotFound
	}
	if err != nil {
		return UserIdentity{}, err
	}

	user.Roles, err = r.GetUserRoles(ctx, user.ID, user.OrganizationID)
	return user, err
}

func (r *AuthRepository) GetOrganizationIDBySlug(ctx context.Context, slug string) (string, error) {
	org, err := r.GetOrganizationBySlug(ctx, strings.TrimSpace(strings.ToLower(slug)))
	if err != nil {
		return "", err
	}
	return org.ID, nil
}

func NormalizeRoleForPolicy(role string) string {
	switch role {
	case "Doctor":
		return "doctor"
	case "Admin":
		return "admin"
	case "Support":
		return "support"
	case "AI-Agent":
		return "ai-agent"
	case "Approver":
		return "approver"
	default:
		return strings.ToLower(role)
	}
}

func PrimaryRoleForPolicy(roles []string, action string) string {
	if len(roles) == 0 {
		return ""
	}

	preferred := map[string][]string{
		"view_patient": {"Doctor", "Admin"},
	}

	if order, ok := preferred[action]; ok {
		for _, want := range order {
			for _, role := range roles {
				if role == want {
					return NormalizeRoleForPolicy(role)
				}
			}
		}
	}

	return NormalizeRoleForPolicy(roles[0])
}
