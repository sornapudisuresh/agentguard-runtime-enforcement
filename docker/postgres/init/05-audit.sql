CREATE TABLE IF NOT EXISTS app.audit_logs (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID REFERENCES app.organizations(id) ON DELETE SET NULL,
    actor           TEXT NOT NULL,
    action          TEXT NOT NULL,
    resource        TEXT NOT NULL,
    decision        TEXT,
    policy          TEXT,
    request_id      TEXT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_audit_logs_org_time ON app.audit_logs (organization_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_audit_logs_actor ON app.audit_logs (actor);
CREATE INDEX IF NOT EXISTS idx_audit_logs_action ON app.audit_logs (action);
CREATE INDEX IF NOT EXISTS idx_audit_logs_request ON app.audit_logs (request_id);

CREATE OR REPLACE FUNCTION app.prevent_audit_log_mutation()
RETURNS trigger AS $$
BEGIN
    RAISE EXCEPTION 'audit_logs entries are immutable';
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS audit_logs_immutable ON app.audit_logs;
CREATE TRIGGER audit_logs_immutable
    BEFORE UPDATE OR DELETE ON app.audit_logs
    FOR EACH ROW EXECUTE FUNCTION app.prevent_audit_log_mutation();
