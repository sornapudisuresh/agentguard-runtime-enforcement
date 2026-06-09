package repository

import (
	"context"
	"errors"
	"time"

	"github.com/agentguard/runtime-enforcement/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RefundRepository struct {
	pool *pgxpool.Pool
}

func NewRefundRepository(pool *pgxpool.Pool) *RefundRepository {
	return &RefundRepository{pool: pool}
}

func (r *RefundRepository) Create(ctx context.Context, req models.RefundRequest) (models.RefundRequest, error) {
	var out models.RefundRequest
	var approverID *string
	var approvalComment *string
	var executedAt *time.Time

	err := r.pool.QueryRow(ctx, `
		INSERT INTO app.refund_requests (
			id, organization_id, workflow_id, run_id, agent, order_id, amount, reason,
			status, policy_decision, needs_approval
		) VALUES (
			COALESCE(NULLIF($1, '')::uuid, gen_random_uuid()),
			$2, $3, NULLIF($4, ''), $5, $6, $7, $8, $9, $10, $11
		)
		RETURNING id, organization_id, workflow_id, COALESCE(run_id, ''), agent, order_id,
		          amount, reason, status, COALESCE(policy_decision, ''), needs_approval,
		          approver_id, approval_comment, created_at, updated_at, executed_at
	`, req.ID, req.OrganizationID, req.WorkflowID, req.RunID, req.Agent, req.OrderID,
		req.Amount, req.Reason, req.Status, req.PolicyDecision, req.NeedsApproval,
	).Scan(
		&out.ID, &out.OrganizationID, &out.WorkflowID, &out.RunID, &out.Agent, &out.OrderID,
		&out.Amount, &out.Reason, &out.Status, &out.PolicyDecision, &out.NeedsApproval,
		&approverID, &approvalComment, &out.CreatedAt, &out.UpdatedAt, &executedAt,
	)
	if err != nil {
		return out, err
	}
	out.ApproverID = approverID
	out.ApprovalComment = approvalComment
	out.ExecutedAt = executedAt
	return out, nil
}

func (r *RefundRepository) GetByID(ctx context.Context, id string) (models.RefundRequest, error) {
	return r.scanOne(ctx, `
		SELECT id, organization_id, workflow_id, COALESCE(run_id, ''), agent, order_id,
		       amount, reason, status, COALESCE(policy_decision, ''), needs_approval,
		       approver_id, approval_comment, created_at, updated_at, executed_at
		FROM app.refund_requests
		WHERE id = $1
	`, id)
}

func (r *RefundRepository) GetByWorkflowID(ctx context.Context, workflowID string) (models.RefundRequest, error) {
	return r.scanOne(ctx, `
		SELECT id, organization_id, workflow_id, COALESCE(run_id, ''), agent, order_id,
		       amount, reason, status, COALESCE(policy_decision, ''), needs_approval,
		       approver_id, approval_comment, created_at, updated_at, executed_at
		FROM app.refund_requests
		WHERE workflow_id = $1
	`, workflowID)
}

func (r *RefundRepository) ListByOrganization(ctx context.Context, orgID string) ([]models.RefundRequest, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, organization_id, workflow_id, COALESCE(run_id, ''), agent, order_id,
		       amount, reason, status, COALESCE(policy_decision, ''), needs_approval,
		       approver_id, approval_comment, created_at, updated_at, executed_at
		FROM app.refund_requests
		WHERE organization_id = $1
		ORDER BY created_at DESC
	`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.RefundRequest
	for rows.Next() {
		item, err := scanRefundRow(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *RefundRepository) UpdateRunID(ctx context.Context, id, runID string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE app.refund_requests SET run_id = $2, updated_at = NOW() WHERE id = $1
	`, id, runID)
	return err
}

func (r *RefundRepository) UpdateStatus(ctx context.Context, id, status string, approverID, comment *string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE app.refund_requests
		SET status = $2,
		    approver_id = COALESCE($3, approver_id),
		    approval_comment = COALESCE($4, approval_comment),
		    updated_at = NOW(),
		    executed_at = CASE WHEN $2 = 'EXECUTED' THEN NOW() ELSE executed_at END
		WHERE id = $1
	`, id, status, approverID, comment)
	return err
}

func (r *RefundRepository) scanOne(ctx context.Context, query string, arg any) (models.RefundRequest, error) {
	row := r.pool.QueryRow(ctx, query, arg)
	item, err := scanRefundRow(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return item, ErrNotFound
	}
	return item, err
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanRefundRow(row rowScanner) (models.RefundRequest, error) {
	var item models.RefundRequest
	err := row.Scan(
		&item.ID, &item.OrganizationID, &item.WorkflowID, &item.RunID, &item.Agent, &item.OrderID,
		&item.Amount, &item.Reason, &item.Status, &item.PolicyDecision, &item.NeedsApproval,
		&item.ApproverID, &item.ApprovalComment, &item.CreatedAt, &item.UpdatedAt, &item.ExecutedAt,
	)
	return item, err
}
