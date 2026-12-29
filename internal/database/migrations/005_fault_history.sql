
CREATE TABLE IF NOT EXISTS fault_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    experiment_id UUID NOT NULL,

    target VARCHAR(255) NOT NULL,

    fault_type VARCHAR(100) NOT NULL,

    status VARCHAR(20) NOT NULL
        CHECK (
            status IN (
                'running',
                'completed',
                'failed',
                'cancelled'
            )
        ),

    error TEXT,

    started_at TIMESTAMPTZ NOT NULL,

    ended_at TIMESTAMPTZ,

    duration_ms BIGINT NOT NULL DEFAULT 0,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_fault_history_experiment
ON fault_history(experiment_id);

CREATE INDEX IF NOT EXISTS idx_fault_history_target
ON fault_history(target);

CREATE INDEX IF NOT EXISTS idx_fault_history_started
ON fault_history(started_at DESC);

CREATE INDEX IF NOT EXISTS idx_fault_history_status
ON fault_history(status);
