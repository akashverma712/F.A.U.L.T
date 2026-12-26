CREATE TABLE IF NOT EXISTS agents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    name VARCHAR(255) NOT NULL,
    hostname VARCHAR(255) NOT NULL,
    ip_address VARCHAR(45),

    status VARCHAR(20) NOT NULL DEFAULT 'offline',

    last_heartbeat TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_agents_status
ON agents(status);

CREATE INDEX IF NOT EXISTS idx_agents_heartbeat
ON agents(last_heartbeat);