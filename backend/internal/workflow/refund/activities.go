package refund

import (
	"context"
	"fmt"
	"log"

	"github.com/agentguard/runtime-enforcement/backend/internal/models"
	"github.com/agentguard/runtime-enforcement/backend/internal/observability"
	"github.com/agentguard/runtime-enforcement/backend/internal/repository"
)

type Activities struct {
	Repo *repository.RefundRepository
}

func NewActivities(repo *repository.RefundRepository) *Activities {
	return &Activities{Repo: repo}
}

func (a *Activities) UpdateStatus(ctx context.Context, update StatusUpdate) error {
	err := a.Repo.UpdateStatus(ctx, update.RefundID, update.Status, update.ApproverID, update.Comment)
	status := "success"
	if err != nil {
		status = "error"
	}
	observability.RecordWorkflowExecution("refund_approval", "update_status", status)
	if update.Status == models.RefundStatusExecuted {
		observability.RecordWorkflowExecution("refund_approval", "workflow_complete", status)
	}
	return err
}

func (a *Activities) ExecuteRefund(ctx context.Context, input ExecuteInput) error {
	refund, err := a.Repo.GetByID(ctx, input.RefundID)
	if err != nil {
		observability.RecordWorkflowExecution("refund_approval", "execute_refund", "error")
		return err
	}
	if refund.Status != models.RefundStatusApproved {
		observability.RecordWorkflowExecution("refund_approval", "execute_refund", "error")
		return fmt.Errorf("refund %s is not approved", input.RefundID)
	}

	log.Printf("executing refund: order=%s amount=%.2f refund_id=%s", input.OrderID, input.Amount, input.RefundID)
	observability.RecordWorkflowExecution("refund_approval", "execute_refund", "success")
	return nil
}
