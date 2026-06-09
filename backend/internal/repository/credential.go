package repository

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/agentguard/runtime-enforcement/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrDuplicateCredential = errors.New("credential already exists for this organization")

var ErrCredentialNotFound = errors.New("credential not found")

type CredentialRepository struct {
	pool *pgxpool.Pool
}

func NewCredentialRepository(pool *pgxpool.Pool) *CredentialRepository {
	return &CredentialRepository{pool: pool}
}

type CreateCredentialParams struct {
	OrganizationID string
	Name           string
	Type           string
	Prefix         string
	ValueHash      string
	ValueEncrypted []byte
	CreatedBy      *string
}

func (r *CredentialRepository) Create(ctx context.Context, p CreateCredentialParams) (models.Credential, error) {
	var cred models.Credential
	err := r.pool.QueryRow(ctx, `
		INSERT INTO app.credentials (
			organization_id, name, type, prefix, value_hash, value_encrypted, created_by
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, organization_id, name, type, prefix, status, version, created_by,
		          usage_count, last_used_at, rotated_at, deactivated_at, created_at, updated_at
	`, p.OrganizationID, p.Name, p.Type, p.Prefix, p.ValueHash, p.ValueEncrypted, p.CreatedBy,
	).Scan(
		&cred.ID, &cred.OrganizationID, &cred.Name, &cred.Type, &cred.Prefix, &cred.Status,
		&cred.Version, &cred.CreatedBy, &cred.UsageCount, &cred.LastUsedAt, &cred.RotatedAt,
		&cred.DeactivatedAt, &cred.CreatedAt, &cred.UpdatedAt,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return cred, ErrDuplicateCredential
		}
		return cred, err
	}
	return cred, nil
}

func (r *CredentialRepository) GetByID(ctx context.Context, orgID, id string) (models.Credential, error) {
	return r.scanCredential(ctx, `
		SELECT id, organization_id, name, type, prefix, status, version, created_by,
		       usage_count, last_used_at, rotated_at, deactivated_at, created_at, updated_at
		FROM app.credentials
		WHERE id = $1 AND organization_id = $2
	`, id, orgID)
}

func (r *CredentialRepository) GetByHash(ctx context.Context, valueHash string) (models.Credential, error) {
	return r.scanCredential(ctx, `
		SELECT id, organization_id, name, type, prefix, status, version, created_by,
		       usage_count, last_used_at, rotated_at, deactivated_at, created_at, updated_at
		FROM app.credentials
		WHERE value_hash = $1
	`, valueHash)
}

func (r *CredentialRepository) ListByOrganization(ctx context.Context, orgID string) ([]models.Credential, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, organization_id, name, type, prefix, status, version, created_by,
		       usage_count, last_used_at, rotated_at, deactivated_at, created_at, updated_at
		FROM app.credentials
		WHERE organization_id = $1
		ORDER BY created_at DESC
	`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.Credential
	for rows.Next() {
		item, err := scanCredentialRow(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *CredentialRepository) Rotate(ctx context.Context, orgID, id, prefix, valueHash string, encrypted []byte) (models.Credential, error) {
	var cred models.Credential
	err := r.pool.QueryRow(ctx, `
		UPDATE app.credentials
		SET prefix = $3,
		    value_hash = $4,
		    value_encrypted = $5,
		    version = version + 1,
		    status = 'active',
		    rotated_at = NOW(),
		    updated_at = NOW(),
		    deactivated_at = NULL
		WHERE id = $1 AND organization_id = $2 AND status = 'active'
		RETURNING id, organization_id, name, type, prefix, status, version, created_by,
		          usage_count, last_used_at, rotated_at, deactivated_at, created_at, updated_at
	`, id, orgID, prefix, valueHash, encrypted).Scan(
		&cred.ID, &cred.OrganizationID, &cred.Name, &cred.Type, &cred.Prefix, &cred.Status,
		&cred.Version, &cred.CreatedBy, &cred.UsageCount, &cred.LastUsedAt, &cred.RotatedAt,
		&cred.DeactivatedAt, &cred.CreatedAt, &cred.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return cred, ErrCredentialNotFound
	}
	return cred, err
}

func (r *CredentialRepository) Deactivate(ctx context.Context, orgID, id string) (models.Credential, error) {
	var cred models.Credential
	err := r.pool.QueryRow(ctx, `
		UPDATE app.credentials
		SET status = 'inactive',
		    deactivated_at = NOW(),
		    updated_at = NOW()
		WHERE id = $1 AND organization_id = $2 AND status = 'active'
		RETURNING id, organization_id, name, type, prefix, status, version, created_by,
		          usage_count, last_used_at, rotated_at, deactivated_at, created_at, updated_at
	`, id, orgID).Scan(
		&cred.ID, &cred.OrganizationID, &cred.Name, &cred.Type, &cred.Prefix, &cred.Status,
		&cred.Version, &cred.CreatedBy, &cred.UsageCount, &cred.LastUsedAt, &cred.RotatedAt,
		&cred.DeactivatedAt, &cred.CreatedAt, &cred.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return cred, ErrCredentialNotFound
	}
	return cred, err
}

func (r *CredentialRepository) RecordUsage(ctx context.Context, orgID, credID string, usageCount int64) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE app.credentials
		SET usage_count = $3,
		    last_used_at = NOW(),
		    updated_at = NOW()
		WHERE id = $1 AND organization_id = $2
	`, credID, orgID, usageCount)
	return err
}

func (r *CredentialRepository) LogUsage(ctx context.Context, credID, orgID, action string, actorID *string, purpose string, metadata map[string]any) error {
	if metadata == nil {
		metadata = map[string]any{}
	}
	raw, err := json.Marshal(metadata)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO app.credential_usage (credential_id, organization_id, action, actor_id, purpose, metadata)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''), $6)
	`, credID, orgID, action, actorID, purpose, raw)
	return err
}

func (r *CredentialRepository) ListUsage(ctx context.Context, orgID, credID string, limit int) ([]models.CredentialUsage, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.pool.Query(ctx, `
		SELECT id, action, actor_id, COALESCE(purpose, ''), metadata, created_at
		FROM app.credential_usage
		WHERE credential_id = $1 AND organization_id = $2
		ORDER BY created_at DESC
		LIMIT $3
	`, credID, orgID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.CredentialUsage
	for rows.Next() {
		var item models.CredentialUsage
		var raw []byte
		if err := rows.Scan(&item.ID, &item.Action, &item.ActorID, &item.Purpose, &raw, &item.CreatedAt); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(raw, &item.Metadata)
		if item.Metadata == nil {
			item.Metadata = map[string]any{}
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *CredentialRepository) scanCredential(ctx context.Context, query string, args ...any) (models.Credential, error) {
	row := r.pool.QueryRow(ctx, query, args...)
	item, err := scanCredentialRow(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return item, ErrCredentialNotFound
	}
	return item, err
}

type credentialScanner interface {
	Scan(dest ...any) error
}

func scanCredentialRow(row credentialScanner) (models.Credential, error) {
	var item models.Credential
	err := row.Scan(
		&item.ID, &item.OrganizationID, &item.Name, &item.Type, &item.Prefix, &item.Status,
		&item.Version, &item.CreatedBy, &item.UsageCount, &item.LastUsedAt, &item.RotatedAt,
		&item.DeactivatedAt, &item.CreatedAt, &item.UpdatedAt,
	)
	return item, err
}

func (r *CredentialRepository) IncrementUsage(ctx context.Context, orgID, credID string) (int64, error) {
	var count int64
	err := r.pool.QueryRow(ctx, `
		UPDATE app.credentials
		SET usage_count = usage_count + 1,
		    last_used_at = NOW(),
		    updated_at = NOW()
		WHERE id = $1 AND organization_id = $2
		RETURNING usage_count
	`, credID, orgID).Scan(&count)
	return count, err
}
