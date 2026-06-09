CREATE TABLE IF NOT EXISTS app.refund_requests (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id  UUID NOT NULL REFERENCES app.organizations(id) ON DELETE CASCADE,
    workflow_id      TEXT NOT NULL,
    run_id           TEXT,
    agent            TEXT NOT NULL,
    order_id         TEXT NOT NULL,
    amount           NUMERIC(12, 2) NOT NULL CHECK (amount > 0),
    reason           TEXT NOT NULL,
    status           TEXT NOT NULL DEFAULT 'PENDING'
                     CHECK (status IN ('PENDING', 'APPROVED', 'REJECTED', 'EXECUTED')),
    policy_decision  TEXT,
    needs_approval   BOOLEAN NOT NULL DEFAULT true,
    approver_id      UUID REFERENCES app.users(id),
    approval_comment TEXT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    executed_at      TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_refund_requests_org ON app.refund_requests (organization_id);
CREATE INDEX IF NOT EXISTS idx_refund_requests_status ON app.refund_requests (status);
CREATE INDEX IF NOT EXISTS idx_refund_requests_workflow ON app.refund_requests (workflow_id);
