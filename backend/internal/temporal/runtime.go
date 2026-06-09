package temporal

import (
	"fmt"

	"github.com/agentguard/runtime-enforcement/backend/internal/config"
	"github.com/agentguard/runtime-enforcement/backend/internal/repository"
	"github.com/agentguard/runtime-enforcement/backend/internal/workflow/refund"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)

func NewClient(cfg config.Config) (client.Client, error) {
	return client.Dial(client.Options{
		HostPort:  cfg.TemporalHost,
		Namespace: cfg.TemporalNamespace,
	})
}

func StartWorker(c client.Client, cfg config.Config, refundRepo *repository.RefundRepository) worker.Worker {
	w := worker.New(c, cfg.TemporalTaskQueue, worker.Options{})
	activities := refund.NewActivities(refundRepo)

	w.RegisterWorkflow(refund.RefundApprovalWorkflow)
	w.RegisterActivity(activities.UpdateStatus)
	w.RegisterActivity(activities.ExecuteRefund)

	go func() {
		if err := w.Run(worker.InterruptCh()); err != nil {
			panic(fmt.Sprintf("temporal worker: %v", err))
		}
	}()

	return w
}
