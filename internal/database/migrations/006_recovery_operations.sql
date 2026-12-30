
CREATE TABLE IF NOT EXISTS recovery_operations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    experiment_id UUID NOT NULL,

    target VARCHAR(255) NOT NULL,

    status VARCHAR(20) NOT NULL
        CHECK (
            status IN (
                'pending',
                'running',
                'completed',
                'failed'
            )
        ),

    error_message TEXT,

    started_at TIMESTAMPTZ,

    completed_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_recovery_experiment
ON recovery_operations(experiment_id);

CREATE INDEX IF NOT EXISTS idx_recovery_status
ON recovery_operations(status);

CREATE INDEX IF NOT EXISTS idx_recovery_created
ON recovery_operations(created_at DESC);
