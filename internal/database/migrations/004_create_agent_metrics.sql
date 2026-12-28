
CREATE TABLE IF NOT EXISTS agent_metrics (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    agent_id UUID NOT NULL REFERENCES agents(id)
        ON DELETE CASCADE,

    cpu_usage_percent DOUBLE PRECISION NOT NULL
        CHECK (cpu_usage_percent BETWEEN 0 AND 100),

    memory_total_kb BIGINT NOT NULL
        CHECK (memory_total_kb >= 0),

    memory_used_kb BIGINT NOT NULL
        CHECK (memory_used_kb >= 0),

    memory_percent DOUBLE PRECISION NOT NULL
        CHECK (memory_percent BETWEEN 0 AND 100),

    process_count INTEGER NOT NULL
        CHECK (process_count >= 0),

    collected_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_agent_metrics_agent_id
ON agent_metrics(agent_id);

CREATE INDEX IF NOT EXISTS idx_agent_metrics_collected_at
ON agent_metrics(collected_at DESC);

CREATE INDEX IF NOT EXISTS idx_agent_metrics_agent_time
ON agent_metrics(agent_id, collected_at DESC);
