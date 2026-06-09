package refund

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/agentguard/runtime-enforcement/backend/internal/models"
	"github.com/agentguard/runtime-enforcement/backend/internal/observability"
	"github.com/agentguard/runtime-enforcement/backend/internal/opa"
	"github.com/agentguard/runtime-enforcement/backend/internal/repository"
	workflowrefund "github.com/agentguard/runtime-enforcement/backend/internal/workflow/refund"
	"github.com/google/uuid"
	"go.temporal.io/sdk/client"
)

var (
	ErrInvalidRequest        = errors.New("agent, order_id, amount, and reason are required")
	ErrPolicyDenied          = errors.New("refund denied by policy")
	ErrNotPending            = errors.New("refund is not awaiting approval")
	ErrAlreadyDecided        = errors.New("refund already decided")
	ErrOrganizationNotFound  = errors.New("organization not found")
	ErrOrganizationRequired  = errors.New("organization is required")
)

type Service struct {
	repo     *repository.RefundRepository
	authRepo *repository.AuthRepository
	opa      *opa.Client
	temporal client.Client
	taskQueue string
}

func NewService(
	refundRepo *repository.RefundRepository,
	authRepo *repository.AuthRepository,
	opaClient *opa.Client,
	temporal client.Client,
	taskQueue string,
) *Service {
	return &Service{
		repo:      refundRepo,
		authRepo:  authRepo,
		opa:       opaClient,
		temporal:  temporal,
		taskQueue: taskQueue,
	}
}

func (s *Service) Create(ctx context.Context, req models.CreateRefundRequest, orgID string) (models.RefundRequest, error) {
	req.Agent = strings.TrimSpace(req.Agent)
	req.OrderID = strings.TrimSpace(req.OrderID)
	req.Reason = strings.TrimSpace(req.Reason)

	if req.Agent == "" || req.OrderID == "" || req.Reason == "" || req.Amount <= 0 {
		return models.RefundRequest{}, ErrInvalidRequest
	}
	if orgID == "" {
		return models.RefundRequest{}, ErrOrganizationRequired
	}

	policy, err := s.opa.EvaluateRefund(ctx, models.RefundPolicyInput{
		Role:   "ai-agent",
		Action: "request_refund",
		Amount: req.Amount,
		Agent:  req.Agent,
		Order:  req.OrderID,
	})
	if err != nil {
		return models.RefundRequest{}, err
	}
	if !policy.Allow {
		reason := policy.DenyReason
		if reason == "" {
			reason = "policy_denied"
		}
		return models.RefundRequest{}, fmt.Errorf("%w: %s", ErrPolicyDenied, reason)
	}

	return s.createWithPolicy(ctx, req, orgID, policy, "")
}

func (s *Service) CreateWithPolicy(ctx context.Context, req models.CreateRefundRequest, orgID string, allow bool, needsApproval bool, policyName string) (models.RefundRequest, error) {
	req.Agent = strings.TrimSpace(req.Agent)
	req.OrderID = strings.TrimSpace(req.OrderID)
	req.Reason = strings.TrimSpace(req.Reason)

	if req.Agent == "" || req.OrderID == "" || req.Reason == "" || req.Amount <= 0 {
		return models.RefundRequest{}, ErrInvalidRequest
	}
	if orgID == "" {
		return models.RefundRequest{}, ErrOrganizationRequired
	}
	if !allow && !needsApproval {
		return models.RefundRequest{}, ErrPolicyDenied
	}

	policyDecision := policyName
	if policyDecision == "" {
		if needsApproval {
			policyDecision = "allow_requires_approval"
		} else {
			policyDecision = "allow"
		}
	}

	return s.createWithPolicy(ctx, req, orgID, models.RefundPolicyResult{
		Allow:         true,
		NeedsApproval: needsApproval,
	}, policyDecision)
}

func (s *Service) createWithPolicy(ctx context.Context, req models.CreateRefundRequest, orgID string, policy models.RefundPolicyResult, policyDecisionOverride string) (models.RefundRequest, error) {
	policyDecision := policyDecisionOverride
	if policyDecision == "" {
		policyDecision = "allow"
		if policy.NeedsApproval {
			policyDecision = "allow_requires_approval"
		}
	}

	refundID := uuid.New().String()
	workflowID := "refund-" + refundID

	record, err := s.repo.Create(ctx, models.RefundRequest{
		ID:             refundID,
		OrganizationID: orgID,
		WorkflowID:     workflowID,
		Agent:          req.Agent,
		OrderID:        req.OrderID,
		Amount:         req.Amount,
		Reason:         req.Reason,
		Status:         models.RefundStatusPending,
		PolicyDecision: policyDecision,
		NeedsApproval:  policy.NeedsApproval,
	})
	if err != nil {
		return models.RefundRequest{}, err
	}

	run, err := s.temporal.ExecuteWorkflow(ctx, client.StartWorkflowOptions{
		ID:        workflowID,
		TaskQueue: s.taskQueue,
	}, workflowrefund.RefundApprovalWorkflow, workflowrefund.WorkflowInput{
		RefundID:       record.ID,
		OrganizationID: orgID,
		Agent:          req.Agent,
		OrderID:        req.OrderID,
		Amount:         req.Amount,
		Reason:         req.Reason,
		NeedsApproval:  policy.NeedsApproval,
	})
	if err != nil {
		return models.RefundRequest{}, err
	}

	if err := s.repo.UpdateRunID(ctx, record.ID, run.GetRunID()); err != nil {
		return models.RefundRequest{}, err
	}
	record.RunID = run.GetRunID()

	return record, nil
}

func (s *Service) Get(ctx context.Context, id string) (models.RefundRequest, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) List(ctx context.Context, orgID string) ([]models.RefundRequest, error) {
	return s.repo.ListByOrganization(ctx, orgID)
}

func (s *Service) Decide(ctx context.Context, id string, decision models.RefundDecisionRequest, approverID string) (models.RefundRequest, error) {
	record, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return record, err
	}
	if !record.NeedsApproval {
		return record, ErrNotPending
	}
	if record.Status != models.RefundStatusPending {
		return record, ErrAlreadyDecided
	}

	err = s.temporal.SignalWorkflow(ctx, record.WorkflowID, record.RunID, workflowrefund.SignalApprovalDecision, workflowrefund.ApprovalDecision{
		Approved:   decision.Approved,
		ApproverID: approverID,
		Comment:    decision.Comment,
	})
	if err != nil {
		return record, err
	}

	outcome := "approved"
	if !decision.Approved {
		outcome = "rejected"
	}
	observability.RecordApprovalDuration(outcome, time.Since(record.CreatedAt))

	return s.repo.GetByID(ctx, id)
}

func (s *Service) ResolveOrganization(ctx context.Context, slug string, jwtOrgID string) (string, error) {
	if jwtOrgID != "" {
		return jwtOrgID, nil
	}
	if slug == "" {
		return "", ErrOrganizationRequired
	}
	orgID, err := s.authRepo.GetOrganizationIDBySlug(ctx, slug)
	if errors.Is(err, repository.ErrNotFound) {
		return "", fmt.Errorf("%w: %q (run signup first — see docs/refund-workflow.md)", ErrOrganizationNotFound, slug)
	}
	return orgID, err
}
