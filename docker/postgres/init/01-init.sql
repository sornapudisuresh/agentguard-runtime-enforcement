-- Application schema bootstrap (Temporal uses its own DB created by auto-setup)
CREATE SCHEMA IF NOT EXISTS app;

CREATE TABLE IF NOT EXISTS app.health_check (
    id         SERIAL PRIMARY KEY,
    checked_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO app.health_check DEFAULT VALUES;
