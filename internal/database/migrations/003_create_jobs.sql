
CREATE TABLE IF NOT EXISTS jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    experiment_id UUID REFERENCES experiments(id)
        ON DELETE SET NULL,

    agent_id UUID REFERENCES agents(id)
        ON DELETE SET NULL,

    job_type VARCHAR(100) NOT NULL,

    payload JSONB NOT NULL DEFAULT '{}'::jsonb,

    status VARCHAR(20) NOT NULL DEFAULT 'queued'
        CHECK (
            status IN (
                'queued',
                'assigned',
                'running',
                'completed',
                'failed'
            )
        ),

    result JSONB,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    assigned_at TIMESTAMPTZ,
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_jobs_status
ON jobs(status);

CREATE INDEX IF NOT EXISTS idx_jobs_agent_id
ON jobs(agent_id);

CREATE INDEX IF NOT EXISTS idx_jobs_created_at
ON jobs(created_at);
