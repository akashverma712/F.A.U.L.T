package agent

import (
	"context"
	"database/sql"

	"github.com/google/uuid"
)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) Register(ctx context.Context, req RegisterRequest, ip string) (*Agent, error) {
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

func (s *Store) Heartbeat(ctx context.Context, id uuid.UUID) error {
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

		err := rows.Scan(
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

		agents = append(agents, a)
	}

	return agents, rows.Err()
}