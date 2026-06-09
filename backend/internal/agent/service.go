package agent

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/agentguard/runtime-enforcement/backend/internal/models"
	"github.com/agentguard/runtime-enforcement/backend/internal/opa"
	refundsvc "github.com/agentguard/runtime-enforcement/backend/internal/refund"
	"github.com/agentguard/runtime-enforcement/backend/internal/repository"
	"github.com/google/uuid"
)

var (
	ErrInvalidRequest     = errors.New("agent, tool, and amount are required")
	ErrUnauthorizedAgent  = errors.New("agent not authorized")
	ErrPolicyDenied       = errors.New("action denied by policy")
	ErrUnsupportedTool    = errors.New("unsupported tool")
	ErrOrganizationRequired = errors.New("organization is required")
)

type Service struct {
	refunds  *refundsvc.Service
	authRepo *repository.AuthRepository
	opa      *opa.Client
}

func NewService(refunds *refundsvc.Service, authRepo *repository.AuthRepository, opaClient *opa.Client) *Service {
	return &Service{refunds: refunds, authRepo: authRepo, opa: opaClient}
}

func (s *Service) Execute(ctx context.Context, req models.AgentExecuteRequest, orgID string, jwtRoles []string) (models.AgentExecuteResponse, error) {
	req.Agent = strings.TrimSpace(req.Agent)
	req.Tool = strings.TrimSpace(req.Tool)

	if req.Agent == "" || req.Tool == "" || req.Amount <= 0 {
		return models.AgentExecuteResponse{}, ErrInvalidRequest
	}
	if orgID == "" {
		return models.AgentExecuteResponse{}, ErrOrganizationRequired
	}
	if len(jwtRoles) > 0 && !slices.Contains(jwtRoles, models.RoleAIAgent) {
		return models.AgentExecuteResponse{}, ErrUnauthorizedAgent
	}

	if req.Tool != "issue_refund" {
		return models.AgentExecuteResponse{}, fmt.Errorf("%w: %s", ErrUnsupportedTool, req.Tool)
	}

	policy, err := s.opa.EvaluateAgent(ctx, models.AgentPolicyInput{
		Agent:  req.Agent,
		Tool:   req.Tool,
		Amount: req.Amount,
		Role:   "ai-agent",
	})
	if err != nil {
		return models.AgentExecuteResponse{}, err
	}

	if !policy.Allow && !policy.NeedsApproval {
		reason := policy.DenyReason
		if reason == "" {
			reason = "policy_denied"
		}
		return models.AgentExecuteResponse{
			Status:   "denied",
			Decision: "deny",
			Reason:   reason,
			Agent:    req.Agent,
			Tool:     req.Tool,
			Amount:   req.Amount,
		}, nil
	}

	orderID := strings.TrimSpace(req.OrderID)
	if orderID == "" {
		orderID = fmt.Sprintf("agent-%s-%s", req.Tool, uuid.New().String()[:8])
	}

	record, err := s.refunds.CreateWithPolicy(ctx, models.CreateRefundRequest{
		Agent:   req.Agent,
		OrderID: orderID,
		Amount:  req.Amount,
		Reason:  fmt.Sprintf("agent tool %s", req.Tool),
	}, orgID, policy.Allow, policy.NeedsApproval, policy.Policy)
	if err != nil {
		return models.AgentExecuteResponse{}, err
	}

	resp := models.AgentExecuteResponse{
		Decision:      "allow",
		Policy:        policy.Policy,
		NeedsApproval: policy.NeedsApproval,
		Agent:         req.Agent,
		Tool:          req.Tool,
		Amount:        req.Amount,
		RefundID:      record.ID,
		WorkflowID:    record.WorkflowID,
	}

	if policy.NeedsApproval {
		resp.Status = "pending_approval"
		return resp, nil
	}

	final, err := s.waitForExecution(ctx, record.ID, 5*time.Second)
	if err != nil {
		resp.Status = "executing"
		return resp, nil
	}
	resp.Status = strings.ToLower(final.Status)
	return resp, nil
}

func (s *Service) waitForExecution(ctx context.Context, refundID string, timeout time.Duration) (models.RefundRequest, error) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		record, err := s.refunds.Get(ctx, refundID)
		if err != nil {
			return record, err
		}
		if record.Status == models.RefundStatusExecuted || record.Status == models.RefundStatusRejected {
			return record, nil
		}
		select {
		case <-ctx.Done():
			return record, ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
	}
	return s.refunds.Get(ctx, refundID)
}

func (s *Service) ResolveOrganization(ctx context.Context, slug string, jwtOrgID string) (string, error) {
	return s.refunds.ResolveOrganization(ctx, slug, jwtOrgID)
}
