package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/agentguard/runtime-enforcement/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrDuplicateUser = errors.New("user already exists")
	ErrInvalidRole   = errors.New("invalid role")
)

type AuthRepository struct {
	pool *pgxpool.Pool
}

func NewAuthRepository(pool *pgxpool.Pool) *AuthRepository {
	return &AuthRepository{pool: pool}
}

func (r *AuthRepository) CreateOrganization(ctx context.Context, name, slug string) (models.Organization, error) {
	var org models.Organization
	err := r.pool.QueryRow(ctx, `
		INSERT INTO app.organizations (name, slug)
		VALUES ($1, $2)
		RETURNING id, name, slug, created_at
	`, name, slug).Scan(&org.ID, &org.Name, &org.Slug, &org.CreatedAt)
	if err != nil {
		return org, err
	}
	return org, nil
}

func (r *AuthRepository) GetOrganizationBySlug(ctx context.Context, slug string) (models.Organization, error) {
	var org models.Organization
	err := r.pool.QueryRow(ctx, `
		SELECT id, name, slug, created_at
		FROM app.organizations
		WHERE slug = $1
	`, slug).Scan(&org.ID, &org.Name, &org.Slug, &org.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return org, ErrNotFound
	}
	return org, err
}

func (r *AuthRepository) CreateUser(ctx context.Context, orgID, email, passwordHash string) (models.User, error) {
	var user models.User
	err := r.pool.QueryRow(ctx, `
		INSERT INTO app.users (organization_id, email, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id, organization_id, email, created_at
	`, orgID, email, passwordHash).Scan(&user.ID, &user.OrganizationID, &user.Email, &user.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return user, ErrDuplicateUser
		}
		return user, err
	}
	return user, nil
}

func (r *AuthRepository) GetUserByEmail(ctx context.Context, orgID, email string) (models.User, string, error) {
	var user models.User
	var passwordHash string
	err := r.pool.QueryRow(ctx, `
		SELECT id, organization_id, email, password_hash, created_at
		FROM app.users
		WHERE organization_id = $1 AND email = $2
	`, orgID, email).Scan(&user.ID, &user.OrganizationID, &user.Email, &passwordHash, &user.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return user, "", ErrNotFound
	}
	return user, passwordHash, err
}

func (r *AuthRepository) GetUserByID(ctx context.Context, userID string) (models.User, error) {
	var user models.User
	err := r.pool.QueryRow(ctx, `
		SELECT id, organization_id, email, created_at
		FROM app.users
		WHERE id = $1
	`, userID).Scan(&user.ID, &user.OrganizationID, &user.Email, &user.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return user, ErrNotFound
	}
	return user, err
}

func (r *AuthRepository) AssignRole(ctx context.Context, userID, orgID, roleName string) error {
	if _, ok := models.ValidRoles[roleName]; !ok {
		return ErrInvalidRole
	}

	tag, err := r.pool.Exec(ctx, `
		INSERT INTO app.user_roles (user_id, role_id, organization_id)
		SELECT $1, r.id, $3
		FROM app.roles r
		WHERE r.name = $2
		ON CONFLICT DO NOTHING
	`, userID, roleName, orgID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("role %q not found", roleName)
	}
	return nil
}

func (r *AuthRepository) GetUserRoles(ctx context.Context, userID, orgID string) ([]string, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT r.name
		FROM app.user_roles ur
		JOIN app.roles r ON r.id = ur.role_id
		WHERE ur.user_id = $1 AND ur.organization_id = $2
		ORDER BY r.name
	`, userID, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roles []string
	for rows.Next() {
		var role string
		if err := rows.Scan(&role); err != nil {
			return nil, err
		}
		roles = append(roles, role)
	}
	return roles, rows.Err()
}

func (r *AuthRepository) StoreRefreshToken(ctx context.Context, userID, tokenHash string, expiresAt time.Time) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO app.refresh_tokens (user_id, token_hash, expires_at)
		VALUES ($1, $2, $3)
	`, userID, tokenHash, expiresAt)
	return err
}

func (r *AuthRepository) GetRefreshToken(ctx context.Context, tokenHash string) (userID string, expiresAt time.Time, revoked bool, err error) {
	var revokedAt *time.Time
	err = r.pool.QueryRow(ctx, `
		SELECT user_id, expires_at, revoked_at
		FROM app.refresh_tokens
		WHERE token_hash = $1
	`, tokenHash).Scan(&userID, &expiresAt, &revokedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", time.Time{}, false, ErrNotFound
	}
	return userID, expiresAt, revokedAt != nil, err
}

func (r *AuthRepository) RevokeRefreshToken(ctx context.Context, tokenHash string) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE app.refresh_tokens
		SET revoked_at = NOW()
		WHERE token_hash = $1 AND revoked_at IS NULL
	`, tokenHash)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *AuthRepository) RevokeAllUserRefreshTokens(ctx context.Context, userID string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE app.refresh_tokens
		SET revoked_at = NOW()
		WHERE user_id = $1 AND revoked_at IS NULL
	`, userID)
	return err
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "duplicate key") || strings.Contains(msg, "unique constraint")
}
