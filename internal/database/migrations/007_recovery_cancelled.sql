ALTER TABLE recovery_operations
DROP CONSTRAINT IF EXISTS recovery_operations_status_check;

ALTER TABLE recovery_operations
ADD CONSTRAINT recovery_operations_status_check
CHECK (
    status IN (
        'pending',
        'running',
        'completed',
        'failed',
        'cancelled'
    )
);