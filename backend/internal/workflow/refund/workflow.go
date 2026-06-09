package refund

import (
	"time"

	"github.com/agentguard/runtime-enforcement/backend/internal/models"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

func RefundApprovalWorkflow(ctx workflow.Context, input WorkflowInput) (WorkflowResult, error) {
	ao := workflow.ActivityOptions{
		StartToCloseTimeout: 30 * time.Second,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval: time.Second,
			MaximumAttempts: 3,
		},
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	activities := Activities{}

	if err := workflow.ExecuteActivity(ctx, activities.UpdateStatus, StatusUpdate{
		RefundID: input.RefundID,
		Status:   models.RefundStatusPending,
	}).Get(ctx, nil); err != nil {
		return WorkflowResult{}, err
	}

	if !input.NeedsApproval {
		if err := workflow.ExecuteActivity(ctx, activities.UpdateStatus, StatusUpdate{
			RefundID: input.RefundID,
			Status:   models.RefundStatusApproved,
		}).Get(ctx, nil); err != nil {
			return WorkflowResult{}, err
		}

		if err := workflow.ExecuteActivity(ctx, activities.ExecuteRefund, ExecuteInput{
			RefundID: input.RefundID,
			OrderID:  input.OrderID,
			Amount:   input.Amount,
		}).Get(ctx, nil); err != nil {
			return WorkflowResult{}, err
		}

		if err := workflow.ExecuteActivity(ctx, activities.UpdateStatus, StatusUpdate{
			RefundID: input.RefundID,
			Status:   models.RefundStatusExecuted,
		}).Get(ctx, nil); err != nil {
			return WorkflowResult{}, err
		}

		return WorkflowResult{RefundID: input.RefundID, Status: models.RefundStatusExecuted}, nil
	}

	var decision ApprovalDecision
	signalChan := workflow.GetSignalChannel(ctx, SignalApprovalDecision)

	if !signalChan.Receive(ctx, &decision) {
		return WorkflowResult{}, workflow.ErrCanceled
	}

	approverID := decision.ApproverID
	comment := decision.Comment

	if !decision.Approved {
		if err := workflow.ExecuteActivity(ctx, activities.UpdateStatus, StatusUpdate{
			RefundID:   input.RefundID,
			Status:     models.RefundStatusRejected,
			ApproverID: &approverID,
			Comment:    &comment,
		}).Get(ctx, nil); err != nil {
			return WorkflowResult{}, err
		}
		return WorkflowResult{RefundID: input.RefundID, Status: models.RefundStatusRejected}, nil
	}

	if err := workflow.ExecuteActivity(ctx, activities.UpdateStatus, StatusUpdate{
		RefundID:   input.RefundID,
		Status:     models.RefundStatusApproved,
		ApproverID: &approverID,
		Comment:    &comment,
	}).Get(ctx, nil); err != nil {
		return WorkflowResult{}, err
	}

	if err := workflow.ExecuteActivity(ctx, activities.ExecuteRefund, ExecuteInput{
		RefundID: input.RefundID,
		OrderID:  input.OrderID,
		Amount:   input.Amount,
	}).Get(ctx, nil); err != nil {
		return WorkflowResult{}, err
	}

	if err := workflow.ExecuteActivity(ctx, activities.UpdateStatus, StatusUpdate{
		RefundID: input.RefundID,
		Status:   models.RefundStatusExecuted,
	}).Get(ctx, nil); err != nil {
		return WorkflowResult{}, err
	}

	return WorkflowResult{RefundID: input.RefundID, Status: models.RefundStatusExecuted}, nil
}
