package agent

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Register(
	ctx context.Context,
	req RegisterRequest,
	ip string,
) (*Agent, error) {
	a := &Agent{}

	err := s.db.QueryRowContext(ctx, `
		INSERT INTO agents (
			name, hostname, ip_address, status, last_heartbeat
		)
		VALUES ($1, $2, $3, 'online', NOW())
		RETURNING id, name, hostname, ip_address, status,
		          last_heartbeat, created_at
	`,
		req.Name,
		req.Hostname,
		ip,
	).Scan(
		&a.ID,
		&a.Name,
		&a.Hostname,
		&a.IPAddress,
		&a.Status,
		&a.LastHeartbeat,
		&a.CreatedAt,
	)

	if err != nil {
		return nil, err
	}

	return a, nil
}

func (s *Store) Heartbeat(
	ctx context.Context,
	id uuid.UUID,
) error {
	result, err := s.db.ExecContext(ctx, `
		UPDATE agents
		SET status = 'online',
		    last_heartbeat = NOW()
		WHERE id = $1
	`, id)

	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (s *Store) List(ctx context.Context) ([]Agent, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, name, hostname, ip_address,
		       status, last_heartbeat, created_at
		FROM agents
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var agents []Agent

	for rows.Next() {
		var a Agent

		if err := rows.Scan(
			&a.ID,
			&a.Name,
			&a.Hostname,
			&a.IPAddress,
			&a.Status,
			&a.LastHeartbeat,
			&a.CreatedAt,
		); err != nil {
			return nil, err
		}

		agents = append(agents, a)
	}

	return agents, rows.Err()
}

func (s *Store) MarkOffline(
	ctx context.Context,
	timeout time.Duration,
) (int64, error) {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}

	result, err := s.db.ExecContext(ctx, `
		UPDATE agents
		SET status = 'offline'
		WHERE status = 'online'
		  AND last_heartbeat < NOW() - ($1 * INTERVAL '1 second')
	`, timeout.Seconds())

	if err != nil {
		return 0, err
	}

	return result.RowsAffected()
}

// SaveMetrics persists an agent's system metrics.
func (s *Store) SaveMetrics(
	ctx context.Context,
	agentID uuid.UUID,
	metrics AgentMetrics,
) error {

	if agentID == uuid.Nil {
		return fmt.Errorf("invalid agent ID")
	}

	if math.IsNaN(metrics.CPUUsagePercent) ||
		math.IsInf(metrics.CPUUsagePercent, 0) ||
		metrics.CPUUsagePercent < 0 ||
		metrics.CPUUsagePercent > 100 {
		return fmt.Errorf("invalid CPU usage percentage")
	}

	if math.IsNaN(metrics.MemoryPercent) ||
		math.IsInf(metrics.MemoryPercent, 0) ||
		metrics.MemoryPercent < 0 ||
		metrics.MemoryPercent > 100 {
		return fmt.Errorf("invalid memory percentage")
	}

	if metrics.MemoryUsedKB > metrics.MemoryTotalKB {
		return fmt.Errorf("memory used cannot exceed total memory")
	}

	if metrics.MemoryTotalKB > math.MaxInt64 ||
		metrics.MemoryUsedKB > math.MaxInt64 {
		return fmt.Errorf("memory metrics exceed PostgreSQL BIGINT range")
	}

	if metrics.ProcessCount < 0 {
		return fmt.Errorf("invalid process count")
	}

	collectedAt := metrics.CollectedAt
	if collectedAt.IsZero() {
		collectedAt = time.Now().UTC()
	}

	_, err := s.db.ExecContext(ctx, `
		INSERT INTO agent_metrics (
			agent_id,
			cpu_usage_percent,
			memory_total_kb,
			memory_used_kb,
			memory_percent,
			process_count,
			collected_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`,
		agentID,
		metrics.CPUUsagePercent,
		int64(metrics.MemoryTotalKB),
		int64(metrics.MemoryUsedKB),
		metrics.MemoryPercent,
		metrics.ProcessCount,
		collectedAt,
	)

	if err != nil {
		return fmt.Errorf("save agent metrics: %w", err)
	}

	return nil
}
