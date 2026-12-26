
CREATE TABLE IF NOT EXISTS experiments (
    id UUID PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    target VARCHAR(255) NOT NULL,
    fault_type VARCHAR(100) NOT NULL,
    duration_seconds INTEGER NOT NULL CHECK (
        duration_seconds BETWEEN 1 AND 3600
    ),
    status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (
            status IN (
                'pending',
                'running',
                'completed',
                'failed',
                'cancelled'
            )
        ),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_experiments_status
ON experiments(status);

CREATE INDEX IF NOT EXISTS idx_experiments_created_at
ON experiments(created_at DESC);
  