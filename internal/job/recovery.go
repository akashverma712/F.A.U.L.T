package job

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

func (s *Store) RequeueStale(ctx context.Context, timeout time.Duration) (int64, error) {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}

	result, err := s.db.ExecContext(ctx, `
		UPDATE jobs
		SET status = 'queued',
		    agent_id = NULL,
		    assigned_at = NULL,
		    started_at = NULL
		WHERE status IN ('assigned', 'running')
		  AND agent_id IN (
		      SELECT id
		      FROM agents
		      WHERE status = 'offline'
		         OR last_heartbeat < NOW() - ($1 * INTERVAL '1 second')
		  )
	`, timeout.Seconds())

	if err != nil {
		return 0, fmt.Errorf("requeue stale jobs: %w", err)
	}

	count, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}

	return count, nil
}

var _ interface {
	RequeueStale(context.Context, time.Duration) (int64, error)
} = (*Store)(nil)

var _ = sql.ErrNoRows
