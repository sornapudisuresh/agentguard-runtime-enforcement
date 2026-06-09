package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/agentguard/runtime-enforcement/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AuditRepository struct {
	pool *pgxpool.Pool
}

func NewAuditRepository(pool *pgxpool.Pool) *AuditRepository {
	return &AuditRepository{pool: pool}
}

type InsertAuditParams struct {
	OrganizationID *string
	Actor          string
	Action         string
	Resource       string
	Decision       *string
	Policy         *string
	RequestID      string
}

func (r *AuditRepository) Insert(ctx context.Context, p InsertAuditParams) (models.AuditLog, error) {
	var entry models.AuditLog
	var decision, policy *string
	err := r.pool.QueryRow(ctx, `
		INSERT INTO app.audit_logs (
			organization_id, actor, action, resource, decision, policy, request_id
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, organization_id, actor, action, resource, decision, policy, request_id, created_at
	`, p.OrganizationID, p.Actor, p.Action, p.Resource, p.Decision, p.Policy, p.RequestID,
	).Scan(
		&entry.ID, &entry.OrganizationID, &entry.Actor, &entry.Action, &entry.Resource,
		&decision, &policy, &entry.RequestID, &entry.Timestamp,
	)
	entry.Decision = decision
	entry.Policy = policy
	return entry, err
}

func (r *AuditRepository) GetByID(ctx context.Context, id string) (models.AuditLog, error) {
	return r.scanOne(ctx, `
		SELECT id, organization_id, actor, action, resource, decision, policy, request_id, created_at
		FROM app.audit_logs WHERE id = $1
	`, id)
}

func (r *AuditRepository) List(ctx context.Context, q models.AuditQuery) ([]models.AuditLog, error) {
	if q.Limit <= 0 || q.Limit > 500 {
		q.Limit = 100
	}

	where := []string{"1=1"}
	args := []any{}
	i := 1

	if q.OrganizationID != "" {
		where = append(where, fmt.Sprintf("organization_id = $%d", i))
		args = append(args, q.OrganizationID)
		i++
	}
	if q.Actor != "" {
		where = append(where, fmt.Sprintf("actor ILIKE $%d", i))
		args = append(args, "%"+q.Actor+"%")
		i++
	}
	if q.Action != "" {
		where = append(where, fmt.Sprintf("action = $%d", i))
		args = append(args, q.Action)
		i++
	}
	if q.Resource != "" {
		where = append(where, fmt.Sprintf("resource ILIKE $%d", i))
		args = append(args, "%"+q.Resource+"%")
		i++
	}
	if q.Decision != "" {
		where = append(where, fmt.Sprintf("decision = $%d", i))
		args = append(args, q.Decision)
		i++
	}
	if q.RequestID != "" {
		where = append(where, fmt.Sprintf("request_id = $%d", i))
		args = append(args, q.RequestID)
		i++
	}

	query := fmt.Sprintf(`
		SELECT id, organization_id, actor, action, resource, decision, policy, request_id, created_at
		FROM app.audit_logs
		WHERE %s
		ORDER BY created_at DESC
		LIMIT $%d
	`, strings.Join(where, " AND "), i)
	args = append(args, q.Limit)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.AuditLog
	for rows.Next() {
		item, err := scanAuditRow(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *AuditRepository) scanOne(ctx context.Context, query string, arg any) (models.AuditLog, error) {
	row := r.pool.QueryRow(ctx, query, arg)
	item, err := scanAuditRow(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return item, ErrNotFound
	}
	return item, err
}

type auditScanner interface {
	Scan(dest ...any) error
}

func scanAuditRow(row auditScanner) (models.AuditLog, error) {
	var item models.AuditLog
	var decision, policy *string
	err := row.Scan(
		&item.ID, &item.OrganizationID, &item.Actor, &item.Action, &item.Resource,
		&decision, &policy, &item.RequestID, &item.Timestamp,
	)
	item.Decision = decision
	item.Policy = policy
	return item, err
}
