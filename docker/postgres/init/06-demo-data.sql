-- Phase 12: Demo data seed (idempotent — safe to re-run)
-- Organization: Acme Health (slug: acme)
-- Password for all demo users: demopass

INSERT INTO app.organizations (name, slug)
VALUES ('Acme Health', 'acme')
ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name;

-- Demo users (bcrypt via pgcrypto — compatible with Go bcrypt)
INSERT INTO app.users (organization_id, email, password_hash)
SELECT o.id, v.email, crypt('demopass', gen_salt('bf'))
FROM app.organizations o
CROSS JOIN (VALUES
    ('admin@acme.com'),
    ('doctor@acme.com'),
    ('agent@acme.com'),
    ('approver@acme.com')
) AS v(email)
WHERE o.slug = 'acme'
ON CONFLICT (organization_id, email) DO UPDATE SET password_hash = EXCLUDED.password_hash;

-- Role assignments
INSERT INTO app.user_roles (user_id, role_id, organization_id)
SELECT u.id, r.id, u.organization_id
FROM (VALUES
    ('admin@acme.com',    'Admin'),
    ('doctor@acme.com',   'Doctor'),
    ('agent@acme.com',    'AI-Agent'),
    ('approver@acme.com', 'Approver')
) AS v(email, role_name)
JOIN app.users u ON u.email = v.email
JOIN app.organizations o ON o.id = u.organization_id AND o.slug = 'acme'
JOIN app.roles r ON r.name = v.role_name
ON CONFLICT DO NOTHING;
