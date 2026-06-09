CREATE TABLE IF NOT EXISTS app.credentials (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id  UUID NOT NULL REFERENCES app.organizations(id) ON DELETE CASCADE,
    name             TEXT NOT NULL,
    type             TEXT NOT NULL
                     CHECK (type IN ('api_key', 'secret', 'service_credential')),
    prefix           TEXT NOT NULL,
    value_hash       TEXT NOT NULL UNIQUE,
    value_encrypted  BYTEA NOT NULL,
    status           TEXT NOT NULL DEFAULT 'active'
                     CHECK (status IN ('active', 'inactive')),
    version          INT NOT NULL DEFAULT 1,
    created_by       UUID REFERENCES app.users(id),
    usage_count      BIGINT NOT NULL DEFAULT 0,
    last_used_at     TIMESTAMPTZ,
    rotated_at       TIMESTAMPTZ,
    deactivated_at   TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (organization_id, name, type)
);

CREATE TABLE IF NOT EXISTS app.credential_usage (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    credential_id  UUID NOT NULL REFERENCES app.credentials(id) ON DELETE CASCADE,
    organization_id UUID NOT NULL REFERENCES app.organizations(id) ON DELETE CASCADE,
    action         TEXT NOT NULL
                   CHECK (action IN ('created', 'rotated', 'deactivated', 'used', 'verified')),
    actor_id       UUID REFERENCES app.users(id),
    purpose        TEXT,
    metadata       JSONB NOT NULL DEFAULT '{}',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_credentials_org ON app.credentials (organization_id);
CREATE INDEX IF NOT EXISTS idx_credentials_status ON app.credentials (organization_id, status);
CREATE INDEX IF NOT EXISTS idx_credentials_hash ON app.credentials (value_hash);
CREATE INDEX IF NOT EXISTS idx_credential_usage_cred ON app.credential_usage (credential_id, created_at DESC);
